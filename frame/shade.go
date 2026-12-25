package frame

import (
	"regexp"
	"strings"

	"github.com/WilberC/tui-kit/theme"
)

// resets matches the escapes that end a style, and with it the surface.
var resets = regexp.MustCompile("\x1b\\[0?m")

// gaps matches the spaces that end a run of one style, when they are long enough
// for the Windows console to rewrite them. See solid.
var gaps = regexp.MustCompile(" {8,}\x1b")

// solid keeps a gap painted behind the Windows console, which sends spaces that
// end a run as "erase characters": some terminals erase without the tint and the
// panel shows holes. A no-break space looks the same and is always sent as text.
func solid(gap string) string { return strings.ReplaceAll(gap, " ", "\u00a0") }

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
			line = gaps.ReplaceAllStringFunc(line, solid)
			lines[i] = tint + strings.TrimSuffix(resets.ReplaceAllString(line, "${0}"+tint), tint) + end
		}
	}
	return strings.Join(lines, "\n")
}
