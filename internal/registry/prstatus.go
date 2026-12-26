package registry

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// PRStatusOptions configures a live GitHub PR status and tracking-issue audit.
type PRStatusOptions struct {
	Repo        string
	BaseBranch  string
	IssueNumber int
	OpenLimit   int
	MergedLimit int
}

// CheckSummary aggregates deduplicated CI check states for a single PR.
type CheckSummary struct {
	Total   int      `json:"total"`
	Pass    int      `json:"pass"`
	Fail    int      `json:"fail"`
	Pending int      `json:"pending"`
	Failing []string `json:"failing,omitempty"`
}

// OpenPRStatus describes one open pull request with CI and review thread health.
type OpenPRStatus struct {
	Number            int          `json:"number"`
	Title             string       `json:"title"`
	HeadBranch        string       `json:"head_branch"`
	URL               string       `json:"url,omitempty"`
	IsDraft           bool         `json:"is_draft"`
	MergeState        string       `json:"merge_state"`
	ReviewDecision    string       `json:"review_decision,omitempty"`
	Checks            CheckSummary `json:"checks"`
	UnresolvedThreads int          `json:"unresolved_threads"`
	TotalThreads      int          `json:"total_threads"`
}

// MergedPRSync records whether a recently merged PR is referenced in the tracking issue.
type MergedPRSync struct {
	Number           int    `json:"number"`
	Title            string `json:"title"`
	MergedAt         string `json:"merged_at"`
	URL              string `json:"url,omitempty"`
	ReflectedInIssue bool   `json:"reflected_in_issue"`
}

// TrackingIssueSync summarizes alignment between recently merged PRs and a tracking issue.
type TrackingIssueSync struct {
	IssueNumber int            `json:"issue_number"`
	Title       string         `json:"title,omitempty"`
	State       string         `json:"state,omitempty"`
	URL         string         `json:"url,omitempty"`
	CheckedPRs  int            `json:"checked_prs"`
	Reflected   int            `json:"reflected"`
	Missing     int            `json:"missing"`
	RecentPRs   []MergedPRSync `json:"recent_prs,omitempty"`
}

// PRStatusReport is the structured result of `lbctl pr-status`.
type PRStatusReport struct {
	CheckedAt     string             `json:"checked_at"`
	Repo          string             `json:"repo"`
	GHAvailable   bool               `json:"gh_available"`
	OpenCount     int                `json:"open_count"`
	OpenPRs       []OpenPRStatus     `json:"open_prs"`
	TrackingIssue *TrackingIssueSync `json:"tracking_issue,omitempty"`
	Warnings      []string           `json:"warnings,omitempty"`
}

// RawCheckItem mirrors entries returned by `gh pr list --json statusCheckRollup`.
type RawCheckItem struct {
	Typename    string `json:"__typename"`
	Name        string `json:"name"`
	Context     string `json:"context"`
	Status      string `json:"status"`
	Conclusion  string `json:"conclusion"`
	State       string `json:"state"`
	StartedAt   string `json:"startedAt"`
	CompletedAt string `json:"completedAt"`
}

type ghPRListItem struct {
	Number            int            `json:"number"`
	Title             string         `json:"title"`
	HeadRefName       string         `json:"headRefName"`
	MergeStateStatus  string         `json:"mergeStateStatus"`
	ReviewDecision    string         `json:"reviewDecision"`
	IsDraft           bool           `json:"isDraft"`
	URL               string         `json:"url"`
	StatusCheckRollup []RawCheckItem `json:"statusCheckRollup"`
}

type gqlPRStatusResp struct {
	Data struct {
		Repository struct {
			OpenPRs struct {
				Nodes []struct {
					Number        int `json:"number"`
					ReviewThreads struct {
						Nodes []struct {
							IsResolved bool `json:"isResolved"`
						} `json:"nodes"`
					} `json:"reviewThreads"`
				} `json:"nodes"`
			} `json:"openPRs"`
			MergedPRs struct {
				Nodes []struct {
					Number   int    `json:"number"`
					Title    string `json:"title"`
					MergedAt string `json:"mergedAt"`
					URL      string `json:"url"`
				} `json:"nodes"`
			} `json:"mergedPRs"`
			Issue *struct {
				Number   int    `json:"number"`
				Title    string `json:"title"`
				State    string `json:"state"`
				URL      string `json:"url"`
				Body     string `json:"body"`
				Comments struct {
					Nodes []struct {
						Body string `json:"body"`
					} `json:"nodes"`
				} `json:"comments"`
			} `json:"issue"`
		} `json:"repository"`
	} `json:"data"`
}

// FetchPRStatus queries GitHub via the gh CLI for open PR health and tracking issue sync.
func FetchPRStatus(opts PRStatusOptions) (*PRStatusReport, error) {
	if strings.TrimSpace(opts.Repo) == "" {
		opts.Repo = "xgo-dev/llgo"
	}
	if opts.OpenLimit <= 0 {
		opts.OpenLimit = 50
	}
	if opts.MergedLimit <= 0 {
		opts.MergedLimit = 20
	}

	rep := &PRStatusReport{
		CheckedAt: time.Now().UTC().Format(time.RFC3339),
		Repo:      opts.Repo,
	}

	ghPath, err := exec.LookPath("gh")
	if err != nil {
		rep.GHAvailable = false
		rep.Warnings = append(rep.Warnings, "gh CLI not found in PATH")
		return rep, fmt.Errorf("gh CLI not found in PATH")
	}
	rep.GHAvailable = true

	prArgs := []string{"pr", "list",
		"--repo", opts.Repo,
		"--state", "open",
		"--limit", strconv.Itoa(opts.OpenLimit),
		"--json", "number,title,headRefName,mergeStateStatus,reviewDecision,isDraft,url,statusCheckRollup",
	}
	if strings.TrimSpace(opts.BaseBranch) != "" {
		prArgs = append(prArgs, "--base", strings.TrimSpace(opts.BaseBranch))
	}
	prListCmd := exec.Command(ghPath, prArgs...)
	rawPRs, err := runCmdCaptureStdout(prListCmd)
	if err != nil {
		return rep, fmt.Errorf("gh pr list (%s): %w", opts.Repo, err)
	}
	var items []ghPRListItem
	if err := json.Unmarshal(rawPRs, &items); err != nil {
		return rep, fmt.Errorf("parse gh pr list JSON: %w", err)
	}

	unresolvedByPR := make(map[int]int)
	totalThreadsByPR := make(map[int]int)

	owner, name, ok := strings.Cut(opts.Repo, "/")
	if !ok || owner == "" || name == "" {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("invalid owner/repo %q; skipping GraphQL thread & issue lookup", opts.Repo))
	} else {
		gql, gqlErr := fetchPRGraphQL(ghPath, owner, name, opts.OpenLimit, opts.IssueNumber, opts.MergedLimit)
		if gqlErr != nil {
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("graphql enrichment failed: %v", gqlErr))
		} else {
			for _, n := range gql.Data.Repository.OpenPRs.Nodes {
				unres := 0
				for _, th := range n.ReviewThreads.Nodes {
					if !th.IsResolved {
						unres++
					}
				}
				unresolvedByPR[n.Number] = unres
				totalThreadsByPR[n.Number] = len(n.ReviewThreads.Nodes)
			}
			if opts.IssueNumber > 0 {
				if gql.Data.Repository.Issue == nil {
					rep.Warnings = append(rep.Warnings, fmt.Sprintf("tracking issue #%d not found in %s", opts.IssueNumber, opts.Repo))
				} else {
					iss := gql.Data.Repository.Issue
					var corpus strings.Builder
					corpus.WriteString(iss.Body)
					for _, c := range iss.Comments.Nodes {
						corpus.WriteByte('\n')
						corpus.WriteString(c.Body)
					}
					recent := make([]MergedPRSync, 0, len(gql.Data.Repository.MergedPRs.Nodes))
					for _, m := range gql.Data.Repository.MergedPRs.Nodes {
						recent = append(recent, MergedPRSync{
							Number:   m.Number,
							Title:    m.Title,
							MergedAt: m.MergedAt,
							URL:      m.URL,
						})
					}
					sync := EvaluateTrackingIssueSync(iss.Number, iss.Title, iss.State, iss.URL, corpus.String(), recent)
					rep.TrackingIssue = &sync
				}
			}
		}
	}

	for _, it := range items {
		st := OpenPRStatus{
			Number:            it.Number,
			Title:             it.Title,
			HeadBranch:        it.HeadRefName,
			URL:               it.URL,
			IsDraft:           it.IsDraft,
			MergeState:        it.MergeStateStatus,
			ReviewDecision:    it.ReviewDecision,
			Checks:            SummarizeChecks(it.StatusCheckRollup),
			UnresolvedThreads: unresolvedByPR[it.Number],
			TotalThreads:      totalThreadsByPR[it.Number],
		}
		rep.OpenPRs = append(rep.OpenPRs, st)
	}
	sort.Slice(rep.OpenPRs, func(i, j int) bool {
		return rep.OpenPRs[i].Number > rep.OpenPRs[j].Number
	})
	rep.OpenCount = len(rep.OpenPRs)
	return rep, nil
}

func fetchPRGraphQL(ghPath, owner, name string, openLimit, issueNum, mergedLimit int) (*gqlPRStatusResp, error) {
	if openLimit <= 0 {
		openLimit = 50
	}
	if openLimit > 100 {
		openLimit = 100
	}
	issueBlock := ""
	if issueNum > 0 {
		issueBlock = fmt.Sprintf(`
    issue(number: %d) {
      number
      title
      state
      url
      body
      comments(last: 30) {
        nodes { body }
      }
    }`, issueNum)
	}

	query := fmt.Sprintf(`
query($owner: String!, $name: String!) {
  repository(owner: $owner, name: $name) {
    openPRs: pullRequests(states: OPEN, first: %d, orderBy: {field: CREATED_AT, direction: DESC}) {
      nodes {
        number
        reviewThreads(first: 100) {
          nodes { isResolved }
        }
      }
    }
    mergedPRs: pullRequests(states: MERGED, first: %d, orderBy: {field: UPDATED_AT, direction: DESC}) {
      nodes {
        number
        title
        mergedAt
        url
      }
    }%s
  }
}`, openLimit, mergedLimit, issueBlock)

	cmd := exec.Command(ghPath, "api", "graphql",
		"-f", "owner="+owner,
		"-f", "name="+name,
		"-f", "query="+query,
	)
	raw, err := runCmdCaptureStdout(cmd)
	if err != nil {
		return nil, err
	}
	var resp gqlPRStatusResp
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("decode graphql response: %w", err)
	}
	return &resp, nil
}

func runCmdCaptureStdout(cmd *exec.Cmd) ([]byte, error) {
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok && len(ee.Stderr) > 0 {
			msg := strings.TrimSpace(string(ee.Stderr))
			if len(msg) > 300 {
				msg = msg[:300] + "..."
			}
			return nil, fmt.Errorf("%v: %s", err, msg)
		}
		return nil, err
	}
	return out, nil
}

// SummarizeChecks deduplicates check runs by name (keeping the latest entry) and counts pass/fail/pending.
func SummarizeChecks(raw []RawCheckItem) CheckSummary {
	type keyed struct {
		name string
		item RawCheckItem
		ts   string
	}
	latest := make(map[string]keyed, len(raw))
	for _, it := range raw {
		name := strings.TrimSpace(it.Name)
		if name == "" {
			name = strings.TrimSpace(it.Context)
		}
		if name == "" {
			name = "unnamed-check"
		}
		ts := it.CompletedAt
		if ts == "" || strings.HasPrefix(ts, "0001-") {
			ts = it.StartedAt
		}
		prev, ok := latest[name]
		if !ok || ts >= prev.ts {
			latest[name] = keyed{name: name, item: it, ts: ts}
		}
	}

	var sum CheckSummary
	for _, k := range latest {
		sum.Total++
		cls := classifyCheck(k.item)
		switch cls {
		case "pass":
			sum.Pass++
		case "fail":
			sum.Fail++
			sum.Failing = append(sum.Failing, k.name)
		default:
			sum.Pending++
		}
	}
	sort.Strings(sum.Failing)
	return sum
}

func classifyCheck(it RawCheckItem) string {
	// StatusContext uses State: SUCCESS, FAILURE, ERROR, PENDING, EXPECTED.
	if it.Typename == "StatusContext" || (it.State != "" && it.Status == "" && it.Conclusion == "") {
		switch strings.ToUpper(it.State) {
		case "SUCCESS":
			return "pass"
		case "FAILURE", "ERROR":
			return "fail"
		default:
			return "pending"
		}
	}
	status := strings.ToUpper(it.Status)
	if status != "" && status != "COMPLETED" {
		return "pending"
	}
	switch strings.ToUpper(it.Conclusion) {
	case "SUCCESS", "NEUTRAL", "SKIPPED":
		return "pass"
	case "FAILURE", "TIMED_OUT", "ACTION_REQUIRED", "STARTUP_FAILURE", "STALE", "CANCELLED":
		return "fail"
	case "":
		return "pending"
	default:
		return "fail"
	}
}

// EvaluateTrackingIssueSync checks whether each recently merged PR number appears in corpus.
func EvaluateTrackingIssueSync(issueNum int, title, state, url, corpus string, recent []MergedPRSync) TrackingIssueSync {
	sync := TrackingIssueSync{
		IssueNumber: issueNum,
		Title:       title,
		State:       state,
		URL:         url,
		CheckedPRs:  len(recent),
		RecentPRs:   make([]MergedPRSync, len(recent)),
	}
	for i, pr := range recent {
		matched := isPRReferenced(corpus, pr.Number)
		pr.ReflectedInIssue = matched
		sync.RecentPRs[i] = pr
		if matched {
			sync.Reflected++
		} else {
			sync.Missing++
		}
	}
	return sync
}

func isPRReferenced(corpus string, prNum int) bool {
	if prNum <= 0 || corpus == "" {
		return false
	}
	numStr := strconv.Itoa(prNum)
	pat := regexp.MustCompile(`(?:^|[^0-9])(?:#` + numStr + `|/pull/` + numStr + `)(?:[^0-9]|$)`)
	return pat.MatchString(corpus)
}

// RenderPRStatusText formats a PRStatusReport for terminal output.
func RenderPRStatusText(rep *PRStatusReport) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("PR Status Dashboard: %s (checked %s, open=%d)\n", rep.Repo, rep.CheckedAt, rep.OpenCount))
	sb.WriteString(strings.Repeat("-", 96) + "\n")
	if len(rep.OpenPRs) == 0 {
		sb.WriteString("  (no open pull requests)\n")
	}
	for _, pr := range rep.OpenPRs {
		draft := ""
		if pr.IsDraft {
			draft = " [DRAFT]"
		}
		sb.WriteString(fmt.Sprintf("  #%-5d %-10s checks=%d/%d/%d (p/f/w) threads=%d/%d  branch=%s%s\n",
			pr.Number, pr.MergeState,
			pr.Checks.Pass, pr.Checks.Fail, pr.Checks.Pending,
			pr.UnresolvedThreads, pr.TotalThreads,
			pr.HeadBranch, draft))
		sb.WriteString(fmt.Sprintf("         %s\n", pr.Title))
		if len(pr.Checks.Failing) > 0 {
			sb.WriteString(fmt.Sprintf("         FAILING: %s\n", strings.Join(pr.Checks.Failing, ", ")))
		}
	}
	if rep.TrackingIssue != nil {
		ti := rep.TrackingIssue
		sb.WriteString("\n")
		sb.WriteString(fmt.Sprintf("Tracking Issue #%d (%s): %s\n", ti.IssueNumber, ti.State, ti.Title))
		sb.WriteString(fmt.Sprintf("  Recently merged PRs checked=%d reflected=%d missing=%d\n", ti.CheckedPRs, ti.Reflected, ti.Missing))
		for _, m := range ti.RecentPRs {
			if !m.ReflectedInIssue {
				sb.WriteString(fmt.Sprintf("  - MISSING #%d (%s): %s\n", m.Number, m.MergedAt, m.Title))
			}
		}
	}
	for _, w := range rep.Warnings {
		sb.WriteString(fmt.Sprintf("  warning: %s\n", w))
	}
	return sb.String()
}

// RenderPRStatusMarkdown formats a PRStatusReport into GitHub-flavored Markdown.
func RenderPRStatusMarkdown(rep *PRStatusReport) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("## PR Status Dashboard: `%s`\n\n", rep.Repo))
	sb.WriteString(fmt.Sprintf("- Checked: `%s` | Open PRs: **%d**\n\n", rep.CheckedAt, rep.OpenCount))

	sb.WriteString("| PR | Title | Branch | Merge State | Checks (P/F/W) | Unresolved Threads | Failing Checks |\n")
	sb.WriteString("|---:|---|---|---|---:|---:|---|\n")
	for _, pr := range rep.OpenPRs {
		prLink := fmt.Sprintf("#%d", pr.Number)
		if pr.URL != "" {
			prLink = fmt.Sprintf("[#%d](%s)", pr.Number, pr.URL)
		}
		title := strings.ReplaceAll(pr.Title, "|", "\\|")
		if pr.IsDraft {
			title = "[DRAFT] " + title
		}
		failing := "-"
		if len(pr.Checks.Failing) > 0 {
			failing = "`" + strings.Join(pr.Checks.Failing, "`, `") + "`"
		}
		sb.WriteString(fmt.Sprintf("| %s | %s | `%s` | `%s` | %d / %d / %d | %d / %d | %s |\n",
			prLink, title, pr.HeadBranch, pr.MergeState,
			pr.Checks.Pass, pr.Checks.Fail, pr.Checks.Pending,
			pr.UnresolvedThreads, pr.TotalThreads, failing))
	}

	if rep.TrackingIssue != nil {
		ti := rep.TrackingIssue
		sb.WriteString(fmt.Sprintf("\n### Tracking Issue #%d Sync Check\n\n", ti.IssueNumber))
		sb.WriteString(fmt.Sprintf("Issue: **%s** (`%s`) -- Checked **%d** recently merged PRs: **%d** reflected, **%d** missing.\n\n",
			ti.Title, ti.State, ti.CheckedPRs, ti.Reflected, ti.Missing))
		if ti.Missing > 0 {
			sb.WriteString("| Merged PR | Merged At | Title | Status |\n")
			sb.WriteString("|---:|---|---|---|\n")
			for _, m := range ti.RecentPRs {
				if !m.ReflectedInIssue {
					link := fmt.Sprintf("#%d", m.Number)
					if m.URL != "" {
						link = fmt.Sprintf("[#%d](%s)", m.Number, m.URL)
					}
					t := strings.ReplaceAll(m.Title, "|", "\\|")
					sb.WriteString(fmt.Sprintf("| %s | `%s` | %s | MISSING |\n", link, m.MergedAt, t))
				}
			}
		}
	}

	if len(rep.Warnings) > 0 {
		sb.WriteString("\n### Warnings\n\n")
		for _, w := range rep.Warnings {
			sb.WriteString(fmt.Sprintf("- %s\n", w))
		}
	}
	return sb.String()
}
