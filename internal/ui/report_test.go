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
	for i := 1; i <= 20; i++ {
		lines = append(lines, fmt.Sprintf("entry %02d", i))
	}
	m := newReportViewer([]ReportSection{{Title: "Overview", Lines: []string{"Complete"}}, {Title: "Details", Lines: lines}}, 40, 10, false)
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
	assertView("Details", "Panel 2/2", "1–3 of 20", "╰")
	m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	assertView("4–6 of 20", "entry 04")
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	assertView("Overview", "Panel 1/2")
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	assertView("5–7 of 20", "entry 05")
	m.Update(tea.WindowSizeMsg{Width: 24, Height: 6})
	assertView("Resize terminal")
	m.Update(tea.WindowSizeMsg{Width: 50, Height: 28})
	assertView("Details", "1–16 of 20")
	m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	assertView("5–20 of 20")
	m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m.Update(tea.KeyMsg{Type: tea.KeyPgUp})
	assertView("1–16 of 20")
}

func TestReportClose(t *testing.T) {
	for _, key := range []tea.KeyMsg{{Type: tea.KeyEsc}, {Type: tea.KeyCtrlC}, {Type: tea.KeyRunes, Runes: []rune{'q'}}} {
		m := newReportViewer([]ReportSection{{Title: "Details"}}, 40, 15, false)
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
	m := newReportViewer([]ReportSection{{Title: "One\nTwo\x1b[2J", Lines: []string{"\x1b[31m" + strings.Repeat("界", 30) + "\x1b[0m\x07"}}}, 28, 8, false)
	view := m.View()
	if strings.ContainsAny(view, "\x1b\x07") || !strings.Contains(view, "One Two") || !strings.Contains(view, "1–1 of 3") {
		t.Fatalf("unexpected sanitized view: %q", view)
	}
	for _, line := range strings.Split(view, "\n") {
		if ansi.StringWidth(line) > 28 {
			t.Fatalf("wide line: %q", line)
		}
	}
	if got := strings.Count(view, "\n") + 1; got >= m.height {
		t.Fatalf("viewer used %d rows of %d", got, m.height)
	}
}
