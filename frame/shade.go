package frame

import (
	"regexp"
	"strings"

	"github.com/WilberC/tui-kit/theme"
)

// resets matches the escapes that end a style, and with it the surface.
var resets = regexp.MustCompile("\x1b\\[0?m")

// Shade paints the panel tint beneath a rendered block, so a surface drawn inline,
// among the shell's own lines, reads as one panel instead of as more output. A
// cell with its own surface (a chip, a selected row) keeps it. The block should be
// a whole frame: the tint covers the cells that exist and invents none.
func Shade(block string) string {
	tint, end, ok := strings.Cut(theme.PanelBG.Render("x"), "x")
	if !ok || tint == "" {
		return block
	}
	lines := strings.Split(block, "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = tint + strings.TrimSuffix(resets.ReplaceAllString(line, "${0}"+tint), tint) + end
		}
	}
	return strings.Join(lines, "\n")
}
