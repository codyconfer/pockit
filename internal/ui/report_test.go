package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestReportNavigation(t *testing.T) {
	var lines []string
	for i := 1; i <= 30; i++ {
		lines = append(lines, fmt.Sprintf("entry %02d", i))
	}
	m := newReportViewer([]ReportSection{{Title: "Overview", Lines: []string{"Complete"}}, {Title: "Details", Lines: lines}}, 40, 14, false, false)
	assertView := func(wants ...string) {
		t.Helper()
		got := m.View()
		for _, want := range wants {
			if !strings.Contains(got, want) {
				t.Fatalf("view missing %q:\n%s", want, got)
			}
		}
	}
	assertView("Overview", "Panel 1/2")
	m.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	assertView("Details", "Panel 2/2", "1–8/30 ↓", "╰")
	m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	assertView("9–16/30 ↑↓", "entry 09")
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	assertView("Overview", "Panel 1/2")
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	assertView("10–17/30 ↑↓", "entry 10")
	m.Update(tea.WindowSizeMsg{Width: 24, Height: 6})
	assertView("Resize terminal")
	m.Update(tea.KeyMsg{Type: tea.KeyTab}) // ignored while too small
	m.Update(tea.WindowSizeMsg{Width: 50, Height: 28})
	assertView("Details", "10–26/30 ↑↓")
	m.Update(tea.KeyMsg{Type: tea.KeyEnd})
	assertView("14–30/30 ↑")
	m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m.Update(tea.KeyMsg{Type: tea.KeyPgUp})
	assertView("1–17/30 ↓")
	m.Update(tea.KeyMsg{Type: tea.KeyEnd})
	m.Update(tea.KeyMsg{Type: tea.KeyHome})
	assertView("1–17/30 ↓")
}

func TestReportClose(t *testing.T) {
	for _, key := range []tea.KeyMsg{{Type: tea.KeyEsc}, {Type: tea.KeyCtrlC}, {Type: tea.KeyRunes, Runes: []rune{'q'}}} {
		m := newReportViewer([]ReportSection{{Title: "Details"}}, 40, 13, false, false)
		_, cmd := m.Update(key)
		if cmd == nil || m.View() != "" {
			t.Fatalf("%q did not close viewer", key)
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Fatalf("%q did not quit", key)
		}
	}
}

func TestReportWrapAndSanitize(t *testing.T) {
	m := newReportViewer([]ReportSection{{Title: "One\nTwo\x1b[2J", Lines: []string{"\x1b[31m" + strings.Repeat("界", 30) + "\x1b[0m\x07"}}}, 28, 14, false, false)
	view := m.View()
	if strings.ContainsAny(view, "\x1b\x07") || !strings.Contains(view, "One Two") || strings.Count(view, "界") != 30 {
		t.Fatalf("unexpected sanitized view: %q", view)
	}
	for _, line := range strings.Split(view, "\n") {
		if ansi.StringWidth(line) > 28 {
			t.Fatalf("wide line: %q", line)
		}
	}
	if got := strings.Count(view, "\n") + 1; got != m.height {
		t.Fatalf("viewer used %d rows, want %d", got, m.height)
	}
}

func TestReportPanelHeights(t *testing.T) {
	sections := []ReportSection{{Title: "First"}, {Title: "Second"}}
	m := newReportViewer(sections, 120, 40, false, false)
	for _, tc := range []struct{ height, rows int }{{40, 23}, {23, 23}, {16, 16}, {14, 14}, {13, 1}, {14, 14}} {
		m.Update(tea.WindowSizeMsg{Width: 120, Height: tc.height})
		view := m.View()
		if got := strings.Count(view, "\n") + 1; got != tc.rows || strings.Contains(view, "Second") {
			t.Fatalf("terminal height %d: got %d rows, want %d and no inactive panel:\n%s", tc.height, got, tc.rows, view)
		}
		if tc.rows > 1 && ansi.StringWidth(strings.SplitN(view, "\n", 2)[0]) != 120 {
			t.Fatal("interactive panel did not follow terminal width beyond 100 columns")
		}
	}
}

func TestReportInactivePreviews(t *testing.T) {
	body := func(label string) []string { return append(make([]string, 12), label) }
	sections := []ReportSection{{Title: "First", Lines: body("first detail")}, {Title: "Second", Lines: body("second detail")}}
	m := newReportViewer(sections, 60, 40, false, true)
	assertStack := func(rows int, visible, hidden string) {
		t.Helper()
		view := m.View()
		if got := strings.Count(view, "\n") + 1; got != rows || !strings.Contains(view, visible) || strings.Contains(view, hidden) {
			t.Fatalf("want %d rows with %q but not %q:\n%s", rows, visible, hidden, view)
		}
	}
	assertStack(21+1+12+2, "first detail", "second detail")
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	assertStack(21+1+12+2, "second detail", "first detail")
	m.Update(tea.WindowSizeMsg{Width: 60, Height: 20})
	assertStack(20, "second detail", "First")
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	assertStack(20, "first detail", "Second")
}

func TestReportResizeRewrapsAndClampsAllPanels(t *testing.T) {
	line := strings.Repeat("x", 75)
	sections := []ReportSection{
		{Title: "First", Lines: []string{line, line, line, line}},
		{Title: "Second", Lines: []string{line, line, line, line}},
	}
	m := newReportViewer(sections, 28, 14, false, false)
	m.Update(tea.KeyMsg{Type: tea.KeyEnd})
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m.Update(tea.KeyMsg{Type: tea.KeyEnd})
	if m.panels[0].scroll.Offset != 8 || m.panels[1].scroll.Offset != 8 {
		t.Fatal("expected 16 physical rows with an eight-row page")
	}
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 14})
	for _, panel := range m.panels {
		if len(panel.lines) != 4 || panel.scroll.Offset != 0 {
			t.Fatalf("resize did not rewrap and clamp %q: %+v", panel.title, panel)
		}
	}
}
