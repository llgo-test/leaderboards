package isa

import (
	"bufio"
	"bytes"
	"fmt"
	"os/exec"
	"regexp"
	"sort"
	"strings"

	"github.com/xgo-dev/llgo-leaderboards/internal/registry"
)

// CellResult captures the audit verdict for one (rule, compiler) pair.
type CellResult struct {
	Compiler       string   `json:"compiler"`
	Status         string   `json:"status"` // PASS, FALLBACK, MISSING
	MatchedSymbols []string `json:"matched_symbols,omitempty"`
	MatchedOps     []string `json:"matched_ops,omitempty"`
	MatchCount     int      `json:"match_count"`
	ForbidHits     []string `json:"forbid_hits,omitempty"`
	Detail         string   `json:"detail,omitempty"`
}

// RuleAudit aggregates verdicts across all compilers for a single ISA rule.
type RuleAudit struct {
	RuleID    string       `json:"rule_id"`
	Benchmark string       `json:"benchmark"`
	Feature   string       `json:"feature"`
	Arch      string       `json:"arch"`
	Cells     []CellResult `json:"cells"`
}

// AuditReport is the top-level structured output of cmd/isa-audit.
type AuditReport struct {
	Arch      string      `json:"arch"`
	Objdump   string      `json:"objdump"`
	Compilers []string    `json:"compilers"`
	Results   []RuleAudit `json:"results"`
}

// DetectObjdump finds llvm-objdump or objdump on PATH.
func DetectObjdump(explicit string) (string, error) {
	if explicit != "" {
		if p, err := exec.LookPath(explicit); err == nil {
			return p, nil
		}
		return "", fmt.Errorf("objdump tool %q not found", explicit)
	}
	for _, cand := range []string{"llvm-objdump", "objdump"} {
		if p, err := exec.LookPath(cand); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("neither llvm-objdump nor objdump found in PATH")
}

// DisassembleSymbols extracts disassembly lines for every symbol in binPath matching symRe.
func DisassembleSymbols(objdumpBin, binPath string, symRe *regexp.Regexp) (matchedSyms []string, lines []string, err error) {
	// First try fast targeted disassembly using nm symbol lookup + --disassemble-symbols.
	if syms := findSymbolsViaNM(binPath, symRe); len(syms) > 0 {
		out, runErr := runTargetedObjdump(objdumpBin, binPath, syms)
		if runErr == nil {
			foundSyms, foundLines := ExtractMatchingFunctions(out, symRe)
			if len(foundLines) > 0 {
				return foundSyms, foundLines, nil
			}
		}
	}

	// Fallback: full objdump -d scan (handles Go Mach-O/ELF binaries where nm omits internal symbols).
	cmd := exec.Command(objdumpBin, "-d", binPath)
	raw, err := cmd.Output()
	if err != nil {
		return nil, nil, fmt.Errorf("%s -d %s: %w", objdumpBin, binPath, err)
	}
	foundSyms, foundLines := ExtractMatchingFunctions(string(raw), symRe)
	return foundSyms, foundLines, nil
}

func findSymbolsViaNM(binPath string, symRe *regexp.Regexp) []string {
	nmBin, err := exec.LookPath("nm")
	if err != nil {
		return nil
	}
	cmd := exec.Command(nmBin, "-j", binPath)
	raw, err := cmd.Output()
	if err != nil {
		// Linux GNU nm uses --defined-only -P rather than macOS -j.
		cmd = exec.Command(nmBin, "--defined-only", "-P", binPath)
		raw, err = cmd.Output()
		if err != nil {
			return nil
		}
	}
	seen := make(map[string]bool)
	var syms []string
	sc := bufio.NewScanner(bytes.NewReader(raw))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) == 0 {
			continue
		}
		name := fields[0]
		if symRe.MatchString(name) && !seen[name] {
			seen[name] = true
			syms = append(syms, name)
		}
	}
	sort.Strings(syms)
	return syms
}

func runTargetedObjdump(objdumpBin, binPath string, syms []string) (string, error) {
	// Guard against excessively long CLI arguments if regex matches dozens of symbols.
	if len(syms) > 24 {
		return "", fmt.Errorf("too many symbols (%d) for targeted mode", len(syms))
	}
	args := []string{"-d"}
	for _, s := range syms {
		args = append(args, "--disassemble-symbols="+s)
	}
	args = append(args, binPath)
	cmd := exec.Command(objdumpBin, args...)
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

var funcHeaderRegex = regexp.MustCompile(`^[0-9a-fA-F]+\s+<([^>]+)>:\s*$`)

// ExtractMatchingFunctions parses objdump -d text and returns disassembly lines
// belonging to functions whose symbol headers match symRe.
func ExtractMatchingFunctions(disasm string, symRe *regexp.Regexp) ([]string, []string) {
	var matchedSyms []string
	var lines []string
	seenSym := make(map[string]bool)
	active := false

	sc := bufio.NewScanner(strings.NewReader(disasm))
	// Allow long instruction lines in large binaries.
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if m := funcHeaderRegex.FindStringSubmatch(line); len(m) == 2 {
			sym := m[1]
			if symRe.MatchString(sym) {
				active = true
				if !seenSym[sym] {
					seenSym[sym] = true
					matchedSyms = append(matchedSyms, sym)
				}
			} else {
				active = false
			}
			continue
		}
		if strings.HasPrefix(line, "Disassembly of section ") {
			active = false
			continue
		}
		if active {
			trimmed := strings.TrimSpace(line)
			if trimmed != "" {
				lines = append(lines, trimmed)
			}
		}
	}
	return matchedSyms, lines
}

// EvaluateDisassembly applies an ISAArchRule to extracted function disassembly lines.
func EvaluateDisassembly(compiler string, matchedSyms, lines []string, archRule registry.ISAArchRule) (CellResult, error) {
	cell := CellResult{
		Compiler:       compiler,
		MatchedSymbols: matchedSyms,
	}
	if len(matchedSyms) == 0 || len(lines) == 0 {
		cell.Status = "MISSING"
		cell.Detail = "target symbol not found"
		return cell, nil
	}

	reqRes := make([]*regexp.Regexp, 0, len(archRule.RequireAny))
	for _, pat := range archRule.RequireAny {
		re, err := regexp.Compile(pat)
		if err != nil {
			return cell, fmt.Errorf("compile require_any %q: %w", pat, err)
		}
		reqRes = append(reqRes, re)
	}
	forbidRes := make([]*regexp.Regexp, 0, len(archRule.ForbidAny))
	for _, pat := range archRule.ForbidAny {
		re, err := regexp.Compile(pat)
		if err != nil {
			return cell, fmt.Errorf("compile forbid_any %q: %w", pat, err)
		}
		forbidRes = append(forbidRes, re)
	}

	opCounts := make(map[string]int)
	forbidSeen := make(map[string]bool)
	totalMatches := 0

	for _, line := range lines {
		lower := strings.ToLower(line)
		for i, fre := range forbidRes {
			if fre.MatchString(line) || fre.MatchString(lower) {
				pat := archRule.ForbidAny[i]
				if !forbidSeen[pat] {
					forbidSeen[pat] = true
					cell.ForbidHits = append(cell.ForbidHits, pat)
				}
			}
		}
		for _, rre := range reqRes {
			if m := rre.FindString(lower); m != "" {
				totalMatches++
				key := strings.Fields(m)[0]
				opCounts[key]++
				break
			}
		}
	}

	ops := make([]string, 0, len(opCounts))
	for op, cnt := range opCounts {
		ops = append(ops, fmt.Sprintf("%s x%d", op, cnt))
	}
	sort.Strings(ops)
	cell.MatchedOps = ops
	cell.MatchCount = totalMatches

	minMatches := archRule.MinMatches
	if minMatches <= 0 {
		minMatches = 1
	}

	if len(cell.ForbidHits) > 0 {
		cell.Status = "FALLBACK"
		cell.Detail = fmt.Sprintf("forbidden fallback matched (%s)", strings.Join(cell.ForbidHits, ", "))
		return cell, nil
	}
	if totalMatches < minMatches {
		cell.Status = "FALLBACK"
		cell.Detail = fmt.Sprintf("scalar/software fallback (%d/%d hw ops)", totalMatches, minMatches)
		return cell, nil
	}
	cell.Status = "PASS"
	cell.Detail = strings.Join(ops, ", ")
	return cell, nil
}

// RenderMarkdown formats an AuditReport as a Markdown ISA utilization matrix.
func RenderMarkdown(rep *AuditReport) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("## Hardware ISA Audit Matrix (`%s`, `%s`)\n\n", rep.Arch, rep.Objdump))
	sb.WriteString("| Rule | Benchmark | Feature |")
	for _, c := range rep.Compilers {
		sb.WriteString(fmt.Sprintf(" `%s` |", c))
	}
	sb.WriteString("\n|---|---|---|")
	for range rep.Compilers {
		sb.WriteString("---|")
	}
	sb.WriteString("\n")

	for _, r := range rep.Results {
		sb.WriteString(fmt.Sprintf("| `%s` | `%s` | %s |", r.RuleID, r.Benchmark, r.Feature))
		cellByComp := make(map[string]CellResult, len(r.Cells))
		for _, cell := range r.Cells {
			cellByComp[cell.Compiler] = cell
		}
		for _, comp := range rep.Compilers {
			cell, ok := cellByComp[comp]
			if !ok {
				sb.WriteString(" - |")
				continue
			}
			switch cell.Status {
			case "PASS":
				sb.WriteString(fmt.Sprintf(" **PASS** (%s) |", cell.Detail))
			case "FALLBACK":
				sb.WriteString(fmt.Sprintf(" FALLBACK (%s) |", cell.Detail))
			default:
				sb.WriteString(" MISSING |")
			}
		}
		sb.WriteString("\n")
	}
	return sb.String()
}
