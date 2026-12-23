package insights

import (
	"fmt"

	"github.com/srz-zumix/gh-review-kit/internal/output"
	"github.com/srz-zumix/go-gh-extension/pkg/render"
)

func RenderValidation(r *render.Renderer, report *ValidationReport) error {
	if r.HasExporter() {
		return r.RenderExportedData(report)
	}
	return output.Text(r, func(line func(string)) {
		line(fmt.Sprintf("Comments: %d", report.Comments))
		line(fmt.Sprintf("PRs:      %d", report.PRs))
		line(fmt.Sprintf("Duplicate comment IDs: %d", report.DuplicateIDs))
		if len(report.Issues) == 0 {
			line("No issues found.")
		} else {
			line(fmt.Sprintf("Issues (%d):", len(report.Issues)))
			for _, issue := range report.Issues {
				line("  - " + issue)
			}
		}
	})
}

func RenderBundle(r *render.Renderer, manifest *BundleManifest, outputDir string) error {
	if r.HasExporter() {
		return r.RenderExportedData(manifest)
	}
	return output.Text(r, func(line func(string)) {
		line(fmt.Sprintf("Wrote %d bundle(s) to %s", len(manifest.Bundles), outputDir))
		for _, b := range manifest.Bundles {
			if b.Group != "" {
				line(fmt.Sprintf("  %s [%s] records=%d bytes=%d", b.File, b.Group, b.Records, b.Bytes))
			} else {
				line(fmt.Sprintf("  %s records=%d bytes=%d", b.File, b.Records, b.Bytes))
			}
		}
	})
}
