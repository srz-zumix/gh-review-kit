package copilot

import (
	"fmt"
	"strings"
	"time"

	"github.com/srz-zumix/gh-review-kit/internal/output"
	"github.com/srz-zumix/go-gh-extension/pkg/gh"
	"github.com/srz-zumix/go-gh-extension/pkg/render"
)

// RenderComments writes comments using r, one "key=value" block per comment,
// separated by blank lines, or as exported data (e.g. JSON) when r has an
// exporter configured via --format/--jq. A table would truncate or wrap the
// comment body unreadably, so a block layout is used instead.
func RenderComments(r *render.Renderer, comments []*Comment) error {
	if r.HasExporter() {
		return r.RenderExportedData(comments)
	}
	return output.Text(r, func(line func(string)) {
		if len(comments) == 0 {
			line("no copilot review comments found")
			return
		}
		for i, c := range comments {
			if i > 0 {
				line("")
			}
			line(fmt.Sprintf("%d %s:%d", c.CommentID, c.Path, c.Line))
			line(fmt.Sprintf("resolved=%t", c.IsResolved))
			line(fmt.Sprintf("outdated=%t", c.IsOutdated))
			line(fmt.Sprintf("url=%s", c.URL))
			writeSources(line, c.Sources)
			line(fmt.Sprintf("body=%s", c.Body))
		}
	})
}

// RenderEvaluationResults writes evaluation results using r, one
// "key=value" block per result, separated by blank lines, or as exported
// data (e.g. JSON) when r has an exporter configured. A table would
// truncate or wrap the verdict reason unreadably, so a block layout is used
// instead.
func RenderEvaluationResults(r *render.Renderer, results []*EvaluationResult) error {
	if r.HasExporter() {
		return r.RenderExportedData(results)
	}
	return output.Text(r, func(line func(string)) {
		if len(results) == 0 {
			line("no copilot review comments found")
			return
		}
		for i, res := range results {
			if i > 0 {
				line("")
			}
			verdict := ""
			reason := ""
			if res.Evaluation != nil {
				verdict = string(res.Evaluation.Verdict)
				reason = res.Evaluation.Reason
			}
			line(fmt.Sprintf("%d %s", res.Comment.CommentID, res.Comment.URL))
			line(fmt.Sprintf("verdict=%s", verdict))
			line(fmt.Sprintf("action=%s", res.Action))
			line(fmt.Sprintf("reason=%s", reason))
			writeSources(line, res.Comment.Sources)
			if res.Reply != nil {
				line(fmt.Sprintf("reply=%s", res.Reply.Status))
				if res.Reply.CommentID != 0 {
					line(fmt.Sprintf("reply_id=%d", res.Reply.CommentID))
				}
				if res.Reply.URL != "" {
					line(fmt.Sprintf("reply_url=%s", res.Reply.URL))
				}
			}
			if res.Error != "" {
				line(fmt.Sprintf("error=%s", res.Error))
			}
		}
		if summary := SummarizeVerdictsBySource(results); hasAttributedSource(summary) {
			line("")
			line("verdicts by source:")
			for _, s := range summary {
				line(fmt.Sprintf("source=%s total=%d valid=%d invalid=%d unclear=%d failed=%d valid_rate=%.0f%%",
					s.Source, s.Total, s.Valid, s.Invalid, s.Unclear, s.Failed, s.ValidRate()*100))
			}
		}
	})
}

// writeSources writes the Copilot code review sources line when there are any.
func writeSources(line func(string), sources []gh.CopilotCodeReviewSource) {
	if len(sources) == 0 {
		return
	}
	names := make([]string, len(sources))
	for i, s := range sources {
		names[i] = FormatSource(s)
	}
	line(fmt.Sprintf("sources=%s", strings.Join(names, ",")))
}

// RenderReviewStatus writes a Copilot review status using r as "key=value"
// lines, or as exported data (e.g. JSON) when r has an exporter configured.
func RenderReviewStatus(r *render.Renderer, status *ReviewStatus) error {
	if r.HasExporter() {
		return r.RenderExportedData(status)
	}
	lastReviewedAt := ""
	if status.LastReviewedAt != nil {
		lastReviewedAt = status.LastReviewedAt.Format(time.RFC3339)
	}
	return output.Text(r, func(line func(string)) {
		line(fmt.Sprintf("#%d", status.PullRequest))
		line(fmt.Sprintf("status=%s", status.Status))
		line(fmt.Sprintf("requested=%t", status.Requested))
		line(fmt.Sprintf("reviews=%d", status.ReviewCount))
		line(fmt.Sprintf("last_review_state=%s", status.LastReviewState))
		line(fmt.Sprintf("last_reviewed_at=%s", lastReviewedAt))
		line(fmt.Sprintf("last_review_effort=%s", status.LastReviewEffort))
		line(fmt.Sprintf("comments=%d", status.Comments))
		line(fmt.Sprintf("unresolved_comments=%d", status.UnresolvedComments))
		line(fmt.Sprintf("head_reviewed=%t", status.HeadReviewed))
	})
}
