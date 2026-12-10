package agent

import (
	"context"
	"strconv"
	"strings"

	"github.com/Autumn-27/norma/agentcore"
	"github.com/neouks/series/sidequestion"
)

func attachSideCapture(ctx context.Context, opts *agentcore.Options) context.Context {
	ri := RunInfoFrom(ctx)
	p := sidequestion.Parent{TaskID: ri.TaskID, ExplorationID: ri.ExplorationID, IntentID: ri.IntentID}
	if suffix, ok := strings.CutPrefix(ri.SessionID, "conv-"); ok {
		if id, err := strconv.ParseInt(suffix, 10, 64); err == nil && id > 0 {
			// Task-scoped conversations still own their snapshots. Keep the
			// original task scope in RunInfo for the conversation's tools.
			p = sidequestion.Parent{ConversationID: id}
		}
	}
	if p.ConversationID == 0 && (p.TaskID == 0 || p.ExplorationID == 0) {
		return ctx
	}
	ctx, opts.Deps = sidequestion.Attach(ctx, p, opts.Deps, opts.Provider)
	return ctx
}
