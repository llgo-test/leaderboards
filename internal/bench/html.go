package bench

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/xgo-dev/llgo-leaderboards/internal/isa"
)

type htmlPayload struct {
	Report   *SuiteReport     `json:"report"`
	ISAAudit *isa.AuditReport `json:"isa_audit,omitempty"`
}

// RenderHTML renders a self-contained single-file interactive HTML5 benchmark dashboard
// with zero external CDN or JS dependencies.
func RenderHTML(rep *SuiteReport, isaAudit *isa.AuditReport) (string, error) {
	payload := htmlPayload{
		Report:   rep,
		ISAAudit: isaAudit,
	}
	rawJSON, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal HTML payload: %w", err)
	}
	// Escape closing script tags safely inside embedded JSON.
	safeJSON := strings.ReplaceAll(string(rawJSON), "</", `<\/`)

	var sb strings.Builder
	sb.WriteString("<!DOCTYPE html>\n<html lang=\"en\">\n<head>\n")
	sb.WriteString("<meta charset=\"utf-8\">\n")
	sb.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	sb.WriteString("<title>LLGo Multi-Compiler Benchmark Dashboard</title>\n")
	sb.WriteString("<style>\n")
	sb.WriteString(dashboardCSS)
	sb.WriteString("\n</style>\n</head>\n<body>\n")
	sb.WriteString(dashboardBodyHTML)
	sb.WriteString("\n<script>\nwindow.__EMBEDDED_DATA__ = ")
	sb.WriteString(safeJSON)
	sb.WriteString(";\n")
	sb.WriteString(dashboardJS)
	sb.WriteString("\n</script>\n</body>\n</html>\n")
	return sb.String(), nil
}
