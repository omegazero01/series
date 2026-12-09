package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// generateFindingReports starts one submission-report writer run per selected
// finding. Unlike the automatic report_finding trigger, this is the explicit
// "出具报告 / 重新出具" path. Runs are queued through the same trigger scheduler,
// so a busy writer agent serializes them.
func (s *Server) generateFindingReports(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FindingIDs []string `json:"finding_ids"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		writeErr(w, 400, "bad request body")
		return
	}
	if len(req.FindingIDs) == 0 {
		writeErr(w, 400, "finding_ids is required")
		return
	}
	if len(req.FindingIDs) > 100 {
		writeErr(w, 400, "too many findings")
		return
	}
	queued := 0
	skipped := make([]map[string]string, 0)
	for _, raw := range req.FindingIDs {
		id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
		if err != nil || id <= 0 {
			skipped = append(skipped, map[string]string{"finding_id": raw, "reason": "invalid finding id"})
			continue
		}
		f, err := s.m.pg.GetFinding(id)
		if err != nil {
			skipped = append(skipped, map[string]string{"finding_id": raw, "reason": err.Error()})
			continue
		}
		if f == nil || f.NodeID == nil || *f.NodeID <= 0 {
			skipped = append(skipped, map[string]string{"finding_id": raw, "reason": "finding has no exploration node"})
			continue
		}
		if f.TaskID == nil {
			skipped = append(skipped, map[string]string{"finding_id": raw, "reason": "finding has no task"})
			continue
		}
		task := s.m.ResolveTask(strconv.FormatInt(*f.TaskID, 10))
		if task == nil {
			skipped = append(skipped, map[string]string{"finding_id": raw, "reason": "task not available (archived or deleted)"})
			continue
		}
		message := fmt.Sprintf("请为漏洞生成提交版报告。finding_id=%d，finding_node_id=%d。先读取漏洞证据与复现记录，再调用 update_finding_submission_report(finding_node_id=%d, report, evidence_version=实际读取版本) 保存。技术细节放进 SERIES:TECHNICAL 注释块，不要调用 update_finding_report，不要重新探测目标。", f.ID, *f.NodeID, *f.NodeID)
		s.StartTriggeredRun("reporter_submission", "提交版报告", message, *f.TaskID, false, task.Description, task.Goal)
		queued++
	}
	writeJSON(w, 200, map[string]any{"queued": queued, "skipped": skipped})
}
