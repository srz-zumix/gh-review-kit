package output

import (
	"strings"

	"github.com/srz-zumix/go-gh-extension/pkg/render"
)

// Text writes literal lines, enclosing them in a code fence for Markdown.
// Callers handle structured export before writing text.
func Text(r *render.Renderer, write func(line func(string))) error {
	if !r.Markdown {
		write(r.WriteLine)
		return nil
	}
	var body strings.Builder
	write(func(line string) {
		body.WriteString(line)
		body.WriteByte('\n')
	})
	if body.Len() == 0 {
		return nil
	}
	return render.WriteMarkdownCodeBlock(r.IO.Out, "text", body.String())
}
