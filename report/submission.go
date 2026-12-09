package report

import (
	"fmt"
	"path"
	"strings"

	"github.com/neouks/series/db"
)

// submissionReportBody is the reviewer-facing submission report. The technical
// appendix lives in ReportDetail and must never be exported with it.
func submissionReportBody(f *db.DBFinding) string {
	if f == nil {
		return ""
	}
	if s := strings.TrimSpace(f.ReportSubmission); s != "" {
		return s
	}
	// Compatibility for findings created before the submission field existed:
	// old rows used Report for the human submission.
	return strings.TrimSpace(f.Report)
}

// FindingReportTitle returns the human-readable report title.
func FindingReportTitle(f *db.DBFinding) string {
	if f == nil {
		return ""
	}
	if strings.TrimSpace(f.Name) != "" {
		return strings.TrimSpace(f.Name)
	}
	if strings.TrimSpace(f.VulnClass) != "" {
		return strings.TrimSpace(f.VulnClass)
	}
	return fmt.Sprintf("finding_%d", f.ID)
}

// FindingReportFilename returns a safe .md filename for a submission report.
func FindingReportFilename(f *db.DBFinding) string {
	title := FindingReportTitle(f)
	name := unsafeFilenameChars.ReplaceAllString(title, "_")
	name = strings.Trim(name, "._")
	if name == "" {
		name = fmt.Sprintf("finding_%d", f.ID)
	}
	if len([]rune(name)) > 100 {
		name = string([]rune(name)[:100])
	}
	return name + ".md"
}

// SingleFindingReportMarkdown renders only the human submission.
func SingleFindingReportMarkdown(f *db.DBFinding) string {
	body := submissionReportBody(f)
	if body == "" {
		return ""
	}
	return body + "\n"
}

// FindingsReportMarkdown combines human submission reports into one file.
func FindingsReportMarkdown(fs []*db.DBFinding) string {
	items := append([]*db.DBFinding(nil), fs...)
	sortFindingsForExport(items)
	var b strings.Builder
	for i, f := range items {
		body := SingleFindingReportMarkdown(f)
		if strings.TrimSpace(body) == "" {
			continue
		}
		if i > 0 && b.Len() > 0 {
			b.WriteString("\n---\n\n")
		}
		b.WriteString(body)
	}
	return b.String()
}

// FindingReportPathBase keeps ZIP entries flat.
func FindingReportPathBase(name string) string {
	return path.Base(name)
}
