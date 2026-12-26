package fzf

import (
	"testing"

	"github.com/junegunn/fzf/src/tui"
)

func TestColorHlBg(t *testing.T) {
	baseTheme, theme, err := parseTheme(tui.Default16, "dark,hl:1,hl-bg:4")
	if err != nil {
		t.Fatalf("parseTheme failed: %v", err)
	}
	tui.InitTheme(theme, baseTheme, false, false, false, false, false, false)
	if tui.ColMatch.Fg() != 1 {
		t.Fatalf("expected ColMatch.Fg() == 1, got %v", tui.ColMatch.Fg())
	}
	if tui.ColMatch.Bg() != 4 {
		t.Fatalf("expected ColMatch.Bg() == 4, got %v", tui.ColMatch.Bg())
	}

	// Without hl-bg, ColMatch.Bg() should fall back to list-bg
	baseFallback, themeFallback, err := parseTheme(tui.Default16, "dark,list-bg:2,hl:1")
	if err != nil {
		t.Fatalf("parseTheme failed: %v", err)
	}
	tui.InitTheme(themeFallback, baseFallback, false, false, false, false, false, false)
	if tui.ColMatch.Bg() != 2 {
		t.Fatalf("expected ColMatch.Bg() fallback to list-bg (2), got %v", tui.ColMatch.Bg())
	}
}
