package insights

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/srz-zumix/gh-review-kit/pkg/insights"
	"github.com/srz-zumix/go-gh-extension/pkg/cmdflags"
	"github.com/srz-zumix/go-gh-extension/pkg/render"
)

// NewValidateCmd creates the 'insights validate' command.
func NewValidateCmd() *cobra.Command {
	var (
		dataset    string
		strict     bool
		outputOpts render.RendererOptions
	)

	cmd := &cobra.Command{
		Use:   "validate",
		Short: "Validate a comments dataset",
		Long: `Validate the schema and integrity of a comments dataset directory.

Checks include schema version, required fields, duplicate IDs, and PR/comment
linkage. Use --strict to exit non-zero when any issue is reported.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if dataset == "" {
				return fmt.Errorf("--dataset is required")
			}
			report, err := insights.Validate(dataset)
			if err != nil {
				return fmt.Errorf("failed to validate dataset %q: %w", dataset, err)
			}
			if err := insights.RenderValidation(render.NewRenderer(outputOpts), report); err != nil {
				return fmt.Errorf("failed to render validation report: %w", err)
			}
			if strict && len(report.Issues) > 0 {
				return fmt.Errorf("validation found %d issue(s)", len(report.Issues))
			}
			return nil
		},
	}

	f := cmd.Flags()
	f.StringVar(&dataset, "dataset", "", "Dataset directory (required)")
	f.BoolVar(&strict, "strict", false, "Exit non-zero when any issue is reported")
	cmdflags.AddFormatFlags(cmd, &outputOpts, "text", []string{"text", render.FormatMarkdown, render.FormatMarkdownShort})
	return cmd
}
