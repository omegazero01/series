package server

import (
	"net/http"
	"strconv"
)

// missingFindingReports lists findings whose human submission report is empty.
// The page and filters mirror the normal findings endpoint so the backfill
// dialog can paginate across the same selection.
func (s *Server) missingFindingReports(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page := findingPaginationParam(q.Get("page"), 1, 0)
	limit := findingPaginationParam(q.Get("limit"), 50, 200)
	filter := findingFilterFromQuery(q)
	filter.MissingSubmission = true
	filter.SummaryOnly = true
	fs, total, err := s.m.pg.ListFindingsPage(filter, page, limit)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	assets := s.resolveFindingAssets(fs)
	out := make([]FindingDTO, 0, len(fs))
	for _, f := range fs {
		out = append(out, findingFromDB(f, assets))
	}
	writeJSON(w, 200, map[string]any{
		"items": out, "total": total, "page": page, "page_size": limit,
	})
}

// Ensure strconv remains referenced if this file grows additional validation.
var _ = strconv.Itoa
