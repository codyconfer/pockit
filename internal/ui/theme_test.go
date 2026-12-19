package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/codyconfer/viewkit/deck"
)

func TestPanelSurfaces(t *testing.T) {
	color, mono := newTerminalTheme(true), newTerminalTheme(false)
	panel := deck.InlinePanel{Title: "Pockit", Lines: []string{"Status", "Details"}, Width: 28}
	for _, tc := range []struct {
		name     string
		tone     panelTone
		bg, text string
	}{
		{"report", neutral, "2;36;46;59", "153"},
		{"working", working, "5;23", "153"},
		{"complete", complete, "5;22", "151"},
		{"review", review, "5;58", "223"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := renderInlinePanel(color, panel, tc.tone, nil)
			plain := renderInlinePanel(mono, panel, tc.tone, nil)
			if ansi.Strip(got) != plain {
				t.Fatalf("color changed panel layout:\n%q\n%q", got, plain)
			}
			if !strings.Contains(got, "38;5;"+tc.text+"m") {
				t.Fatalf("missing emphasis: %q", got)
			}
			for _, row := range strings.Split(got, "\n") {
				base := "\x1b[38;5;252;48;" + tc.bg + "m"
				if !strings.HasPrefix(row, base) || !strings.HasSuffix(row, "\x1b[0m") || ansi.StringWidth(row) != panel.Width {
					t.Fatalf("incorrect surface or row width: %q", row)
				}
				for _, span := range strings.Split(strings.TrimSuffix(row, "\x1b[0m"), "\x1b[0m")[1:] {
					if !strings.HasPrefix(span, base) {
						t.Fatalf("surface not restored after nested reset: %q", row)
					}
				}
			}
		})
	}
}

func TestReportThemeAndResponsiveKeycaps(t *testing.T) {
	sections := []ReportSection{
		{Title: "Details", Lines: strings.Split(strings.Repeat("row\n", 30), "\n")},
		{Title: "Overview"},
	}
	m := newReportViewer(sections, 64, 14, true, false)
	wide := m.View()
	for _, mark := range []string{"48;2;36;46;59m", "48;5;23m", "Panel 1/2", "Tab/⇧Tab", "PgUp/PgDn"} {
		if !strings.Contains(wide, mark) {
			t.Fatalf("wide report missing %q: %q", mark, wide)
		}
	}
	m.resize(reportMinWidth, reportMinHeight)
	view := m.View()
	for _, line := range strings.Split(view, "\n") {
		if ansi.StringWidth(line) > reportMinWidth {
			t.Fatalf("narrow viewer wrapped: %q", line)
		}
	}
	for _, mark := range []string{"close", "Tab", "↑↓"} {
		if !strings.Contains(view, mark) {
			t.Fatalf("narrow report missing %q: %q", mark, view)
		}
	}
	if strings.Contains(view, "PgUp/PgDn") {
		t.Fatalf("page hint should be omitted on narrow terminals: %q", view)
	}
	plain := newReportViewer(sections, 64, 14, false, false).View()
	if !strings.Contains(plain, "[q] close") || strings.Contains(plain, "\x1b") {
		t.Fatalf("incorrect monochrome keycaps: %q", plain)
	}
}
