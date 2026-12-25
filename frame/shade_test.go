package frame_test

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/WilberC/tui-kit/chip"
	"github.com/WilberC/tui-kit/frame"
	"github.com/WilberC/tui-kit/text"
	"github.com/WilberC/tui-kit/theme"
)

// Every cell of a shaded block wears the panel tint, except a cell that brought
// its own surface; the words and widths stay as they were.
func TestShadePaintsEveryCellWithoutASurface(t *testing.T) {
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })

	f := frame.Frame{Title: theme.GoldBold.Render("product"), Width: 40}
	plain := frame.Layout(f, f.Row(""), f.Row("bare "+theme.Muted.Render("muted")+" after"), f.Row(chip.Pair(theme.ChipText, "enter", "apply")))
	shaded := frame.Shade(plain)
	if text.Plain(shaded) != text.Plain(plain) {
		t.Fatalf("the shade changed the words:\n%s", text.Plain(shaded))
	}
	tint := strings.SplitN(theme.PanelBG.Render("x"), "x", 2)[0]
	tint = strings.TrimSuffix(strings.TrimPrefix(tint, "\x1b["), "m")
	slab := strings.TrimSuffix(strings.TrimPrefix(strings.SplitN(lipgloss.NewStyle().Background(theme.ColorChip).Render("x"), "x", 2)[0], "\x1b["), "m")
	slabs := 0
	for _, line := range strings.Split(shaded, "\n") {
		bg := ""
		for rest := line; rest != ""; {
			if strings.HasPrefix(rest, "\x1b[") {
				end := strings.IndexByte(rest, 'm')
				params := rest[2:end]
				switch {
				case params == "0" || params == "":
					bg = ""
				case strings.Contains(params, tint):
					bg = tint
				case strings.Contains(params, slab):
					bg = slab
				}
				rest = rest[end+1:]
				continue
			}
			if bg == "" {
				t.Fatalf("a cell has no surface before %q in %q", rest, line)
			}
			if bg == slab {
				slabs++
			}
			rest = rest[1:]
		}
		if bg != "" {
			t.Fatalf("the tint leaks past the line: %q", line)
		}
	}
	if slabs == 0 {
		t.Fatal("the chip lost its own slab")
	}
}

// Without colour, or with an empty panel role, the block is untouched.
func TestShadeWithoutATintIsTheBlock(t *testing.T) {
	previous := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(previous); _ = theme.Use(theme.TokyoNight()) })
	lipgloss.SetColorProfile(termenv.Ascii)
	if got := frame.Shade("a\nb"); got != "a\nb" {
		t.Fatalf("%q", got)
	}
	lipgloss.SetColorProfile(termenv.TrueColor)
	them := theme.TokyoNight()
	them.Panel = ""
	if err := theme.Use(them); err != nil {
		t.Fatal(err)
	}
	if got := frame.Shade("a\nb"); got != "a\nb" {
		t.Fatalf("%q", got)
	}
}
