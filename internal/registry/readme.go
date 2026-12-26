package registry

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	boardsBeginMarker  = "<!-- BEGIN:BOARDS -->"
	boardsEndMarker    = "<!-- END:BOARDS -->"
	roadmapBeginMarker = "<!-- BEGIN:ROADMAP -->"
	roadmapEndMarker   = "<!-- END:ROADMAP -->"
)

// RenderBoardsSection deterministically renders the external leaderboards,
// self-hosted reference suites, and archived exclusions tables.
func RenderBoardsSection(reg *BoardsRegistry) string {
	var sb strings.Builder
	sb.WriteString("### External Public Leaderboards\n\n")
	sb.WriteString("| Tier | Board | Upstream | Category | Status | Pin | Mirror / PR |\n")
	sb.WriteString("|---|---|---|---|---|---|---|\n")
	for _, b := range reg.Boards {
		if b.Tier == "REF" {
			continue
		}
		pin := formatPins(b.PinnedVersions)
		mirror := "-"
		if b.EntryDir != "" {
			mirror = fmt.Sprintf("[`%s`](%s)", b.EntryDir, b.EntryDir)
		}
		if b.PRURL != "" {
			if mirror == "-" {
				mirror = fmt.Sprintf("[PR](%s)", b.PRURL)
			} else {
				mirror = fmt.Sprintf("%s / [PR](%s)", mirror, b.PRURL)
			}
		}
		sb.WriteString(fmt.Sprintf("| %s | **%s** | [`%s`](%s) | `%s` | `%s` | `%s` | %s |\n",
			b.Tier, b.Name, b.UpstreamRepo, b.UpstreamURL, b.Category, b.Status, pin, mirror))
	}

	var refs []Board
	for _, b := range reg.Boards {
		if b.Tier == "REF" {
			refs = append(refs, b)
		}
	}
	if len(refs) > 0 {
		sb.WriteString("\n### Self-Hosted Reference Suites\n\n")
		sb.WriteString("| Suite | Upstream | Category | Status | Notes |\n")
		sb.WriteString("|---|---|---|---|---|\n")
		for _, r := range refs {
			sb.WriteString(fmt.Sprintf("| **%s** | [`%s`](%s) | `%s` | `%s` | %s |\n",
				r.Name, r.UpstreamRepo, r.UpstreamURL, r.Category, r.Status, r.Notes))
		}
	}

	if len(reg.ArchivedExclusions) > 0 {
		sb.WriteString("\n### Archived & Excluded Boards\n\n")
		sb.WriteString("| Board | Upstream | Excluded Since | Reason |\n")
		sb.WriteString("|---|---|---|---|\n")
		for _, ex := range reg.ArchivedExclusions {
			sb.WriteString(fmt.Sprintf("| %s | [`%s`](%s) | `%s` | %s |\n",
				ex.Name, ex.UpstreamRepo, ex.UpstreamURL, ex.ExcludedSince, ex.Reason))
		}
	}
	return strings.TrimRight(sb.String(), "\n")
}

// RenderRoadmapSection deterministically renders the two-level checklist.
func RenderRoadmapSection(reg *RoadmapRegistry) string {
	totalItems := 0
	doneItems := 0
	for _, cat := range reg.Categories {
		for _, item := range cat.Items {
			totalItems++
			if item.Done {
				doneItems++
			}
		}
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Progress: **%d / %d** items completed (generated from `registry/roadmap.json`; run `go run ./cmd/lbctl sync-readme` after updates).\n\n", doneItems, totalItems))

	for _, cat := range reg.Categories {
		catDone := 0
		for _, item := range cat.Items {
			if item.Done {
				catDone++
			}
		}
		catMark := " "
		if catDone == len(cat.Items) && len(cat.Items) > 0 {
			catMark = "x"
		}
		sb.WriteString(fmt.Sprintf("- [%s] **%s** (`%d/%d`)\n", catMark, cat.Title, catDone, len(cat.Items)))
		for _, item := range cat.Items {
			mark := " "
			if item.Done {
				mark = "x"
			}
			if strings.TrimSpace(item.Notes) != "" {
				sb.WriteString(fmt.Sprintf("  - [%s] %s -- _%s_\n", mark, item.Title, item.Notes))
			} else {
				sb.WriteString(fmt.Sprintf("  - [%s] %s\n", mark, item.Title))
			}
		}
	}
	return strings.TrimRight(sb.String(), "\n")
}

// SyncReadme renders generated sections into README.md or checks for drift.
func SyncReadme(root string, checkOnly bool) (bool, error) {
	boards, err := LoadBoards(root)
	if err != nil {
		return false, err
	}
	roadmap, err := LoadRoadmap(root)
	if err != nil {
		return false, err
	}
	readmePath := filepath.Join(root, "README.md")
	origBytes, err := os.ReadFile(readmePath)
	if err != nil {
		return false, fmt.Errorf("read README.md: %w", err)
	}
	orig := string(origBytes)

	updated, err := replaceMarkerSection(orig, boardsBeginMarker, boardsEndMarker, RenderBoardsSection(boards))
	if err != nil {
		return false, err
	}
	updated, err = replaceMarkerSection(updated, roadmapBeginMarker, roadmapEndMarker, RenderRoadmapSection(roadmap))
	if err != nil {
		return false, err
	}

	if updated == orig {
		return false, nil
	}
	if checkOnly {
		return true, nil
	}
	if err := os.WriteFile(readmePath, []byte(updated), 0o644); err != nil {
		return true, fmt.Errorf("write README.md: %w", err)
	}
	return true, nil
}

func replaceMarkerSection(doc, beginMarker, endMarker, body string) (string, error) {
	bIdx := strings.Index(doc, beginMarker)
	if bIdx < 0 {
		return "", fmt.Errorf("missing marker %q in README.md", beginMarker)
	}
	eIdx := strings.Index(doc, endMarker)
	if eIdx < 0 || eIdx < bIdx {
		return "", fmt.Errorf("missing or misplaced marker %q in README.md", endMarker)
	}
	before := doc[:bIdx+len(beginMarker)]
	after := doc[eIdx:]
	return before + "\n\n" + body + "\n\n" + after, nil
}

func formatPins(pins map[string]string) string {
	if len(pins) == 0 {
		return "-"
	}
	keys := make([]string, 0, len(pins))
	for k := range pins {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s@%s", k, pins[k]))
	}
	return strings.Join(parts, ", ")
}
