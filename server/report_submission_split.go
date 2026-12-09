package server

import (
	"regexp"
	"strings"
)

// The submission reporter may append an internal technical appendix. The
// human report stays below the fold; the appendix is stored in report_detail
// and rendered in a collapsed <details> block (never exported).
const (
	submissionReportTechnicalBegin = "<!-- SERIES:TECHNICAL:BEGIN -->"
	submissionReportTechnicalEnd   = "<!-- SERIES:TECHNICAL:END -->"
)

var submissionReportTechnicalBlock = regexp.MustCompile(`(?s)\n?<!--\s*SERIES:TECHNICAL:BEGIN\s*-->.*?<!--\s*SERIES:TECHNICAL:END\s*-->\n?`)

// splitSubmissionReport returns the human submission and the full technical
// detail. A report without the marker is kept intact in both projections so no
// content is silently lost.
func splitSubmissionReport(raw string) (human, detail string) {
	detail = strings.TrimSpace(raw)
	if detail == "" {
		return "", ""
	}
	human = strings.TrimSpace(submissionReportTechnicalBlock.ReplaceAllString(detail, "\n"))
	if human == "" {
		human = detail
	}
	return human, detail
}
