package registry

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// MonitorReport summarizes live upstream telemetry queried via gh api.
type MonitorReport struct {
	CheckedAt         string             `json:"checked_at"`
	GHAvailable       bool               `json:"gh_available"`
	CompilerRepo      string             `json:"compiler_repo"`
	LatestCompilerTag string             `json:"latest_compiler_tag,omitempty"`
	ActionNeededCount int                `json:"action_needed_count"`
	BoardStatuses     []BoardMonitorItem `json:"board_statuses"`
	Warnings          []string           `json:"warnings,omitempty"`
}

// BoardMonitorItem holds live status for a single tracked board.
type BoardMonitorItem struct {
	ID           string   `json:"id"`
	UpstreamRepo string   `json:"upstream_repo"`
	Status       string   `json:"status"`
	Archived     bool     `json:"archived"`
	PushedAt     string   `json:"pushed_at,omitempty"`
	PRState      string   `json:"pr_state,omitempty"`
	PRMergeable  string   `json:"pr_mergeable,omitempty"`
	PinDrift     bool     `json:"pin_drift"`
	ActionNeeded bool     `json:"action_needed"`
	Reasons      []string `json:"reasons,omitempty"`
}

var ghPRRegex = regexp.MustCompile(`^https://github\.com/([^/]+/[^/]+)/pull/([0-9]+)`)

// RunMonitor queries GitHub API via the gh CLI when available.
func RunMonitor(root string) (*MonitorReport, error) {
	boards, err := LoadBoards(root)
	if err != nil {
		return nil, err
	}

	report := &MonitorReport{
		CheckedAt:    time.Now().UTC().Format(time.RFC3339),
		CompilerRepo: boards.CompilerRepo,
	}

	ghPath, err := exec.LookPath("gh")
	if err != nil {
		report.GHAvailable = false
		report.Warnings = append(report.Warnings, "gh CLI not found in PATH; skipped live GitHub API queries")
		return report, nil
	}
	report.GHAvailable = true

	// Check latest compiler release tag if available.
	if boards.CompilerRepo != "" {
		tag, err := fetchLatestReleaseTag(ghPath, boards.CompilerRepo)
		if err != nil {
			report.Warnings = append(report.Warnings, fmt.Sprintf("compiler release lookup (%s): %v", boards.CompilerRepo, err))
		} else {
			report.LatestCompilerTag = tag
		}
	}

	for _, b := range boards.Boards {
		item := BoardMonitorItem{
			ID:           b.ID,
			UpstreamRepo: b.UpstreamRepo,
			Status:       b.Status,
		}
		if b.UpstreamHost != "github" {
			report.BoardStatuses = append(report.BoardStatuses, item)
			continue
		}

		repoMeta, err := fetchGHRepo(ghPath, b.UpstreamRepo)
		if err != nil {
			report.Warnings = append(report.Warnings, fmt.Sprintf("repo %s: %v", b.UpstreamRepo, err))
		} else {
			item.Archived = repoMeta.Archived
			item.PushedAt = repoMeta.PushedAt
			if repoMeta.Archived {
				item.ActionNeeded = true
				item.Reasons = append(item.Reasons, "upstream repository archived")
			}
		}

		if report.LatestCompilerTag != "" {
			if pinned, ok := b.PinnedVersions["llgo"]; ok && pinned != "" && pinned != report.LatestCompilerTag {
				item.PinDrift = true
				item.Reasons = append(item.Reasons, fmt.Sprintf("pinned llgo %s differs from latest release %s", pinned, report.LatestCompilerTag))
			}
		}

		if m := ghPRRegex.FindStringSubmatch(b.PRURL); len(m) == 3 {
			prMeta, err := fetchGHPR(ghPath, m[1], m[2])
			if err != nil {
				report.Warnings = append(report.Warnings, fmt.Sprintf("PR %s: %v", b.PRURL, err))
			} else {
				item.PRState = prMeta.State
				item.PRMergeable = prMeta.MergeableState
				if prMeta.State == "closed" && !prMeta.Merged {
					item.ActionNeeded = true
					item.Reasons = append(item.Reasons, "PR closed without merge")
				}
				if prMeta.Merged && b.Status != "merged" {
					item.ActionNeeded = true
					item.Reasons = append(item.Reasons, "PR merged upstream; update registry status to merged")
				}
				if prMeta.MergeableState == "dirty" {
					item.ActionNeeded = true
					item.Reasons = append(item.Reasons, "PR has merge conflicts")
				}
			}
		}

		if item.ActionNeeded {
			report.ActionNeededCount++
		}
		report.BoardStatuses = append(report.BoardStatuses, item)
	}
	return report, nil
}

type ghRepoResp struct {
	Archived bool   `json:"archived"`
	PushedAt string `json:"pushed_at"`
}

type ghPRResp struct {
	State          string `json:"state"`
	Merged         bool   `json:"merged"`
	MergeableState string `json:"mergeable_state"`
}

type ghReleaseResp struct {
	TagName string `json:"tag_name"`
}

func runGHAPI(ghPath, endpoint string) ([]byte, error) {
	cmd := exec.Command(ghPath, "api", endpoint)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("gh api %s: %w", endpoint, err)
	}
	return out, nil
}

func fetchGHRepo(ghPath, repo string) (*ghRepoResp, error) {
	raw, err := runGHAPI(ghPath, "repos/"+repo)
	if err != nil {
		return nil, err
	}
	var resp ghRepoResp
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func fetchGHPR(ghPath, repo, num string) (*ghPRResp, error) {
	raw, err := runGHAPI(ghPath, fmt.Sprintf("repos/%s/pulls/%s", repo, num))
	if err != nil {
		return nil, err
	}
	var resp ghPRResp
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func fetchLatestReleaseTag(ghPath, repo string) (string, error) {
	raw, err := runGHAPI(ghPath, "repos/"+repo+"/releases/latest")
	if err != nil {
		return "", err
	}
	var resp ghReleaseResp
	if err := json.Unmarshal(raw, &resp); err != nil {
		return "", err
	}
	return strings.TrimSpace(resp.TagName), nil
}
