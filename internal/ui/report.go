package ui

import (
	"context"
	"fmt"
	"io"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/codyconfer/viewkit/console"
	"github.com/codyconfer/viewkit/keys"
	"github.com/codyconfer/viewkit/layout"
)

const (
	reportMinWidth  = 28
	reportFooter    = 2
	reportCompact   = 12
	reportExpanded  = 21
	reportChrome    = 4 // borders, title, and the space below the title
	reportMinHeight = reportCompact + reportFooter

	reportHome keys.Action = "report.home"
	reportEnd  keys.Action = "report.end"
)

// ReportSection is a titled, scrollable panel of untrusted display text.
type ReportSection struct {
	Title string
	Lines []string
}

// ReportSize enables the viewer only for terminal pairs with room for the
// panel and its controls. It never opens /dev/tty for redirected input.
func ReportSize(in io.Reader, out io.Writer, plain bool) (width, height int, ok bool) {
	if plain || !terminalInput(in) || !console.Detect(out).ANSI {
		return 0, 0, false
	}
	width, height, ok = terminalSize(out)
	return width, height, ok && width >= reportMinWidth && height >= reportMinHeight
}

// BrowseReport temporarily owns the terminal below the printed report summary.
// Like a pager, dismissing the viewer does not change the command's result.
func BrowseReport(ctx context.Context, in io.Reader, out io.Writer, sections []ReportSection, width, height int, showInactive bool) error {
	if len(sections) == 0 || ctx.Err() != nil {
		return nil
	}
	m := newReportViewer(sections, width, height, colorEnabled(out), showInactive)
	_, err := tea.NewProgram(m, tea.WithInput(in), tea.WithOutput(out), tea.WithContext(ctx), tea.WithoutSignalHandler()).Run()
	if ctx.Err() != nil {
		return nil
	}
	return err
}

type reportPanel struct {
	title  string
	lines  []string
	scroll layout.ScrollState
}

type reportViewer struct {
	sections      []ReportSection
	panels        []reportPanel
	focus         int
	width, height int
	wrappedWidth  int
	stackOffset   int
	theme         terminalTheme
	bindings      *keys.Map
	showInactive  bool
	closed        bool
}

func newReportViewer(sections []ReportSection, width, height int, color, showInactive bool) *reportViewer {
	t := newTerminalTheme(color)
	scheme := t.scope.Keys.With(keys.Binding{Action: keys.Quit, Keys: []string{"q", "esc", "ctrl+c"}, Glyph: "q"})
	bindings := []keys.Binding{
		{Action: reportHome, Keys: []string{"home"}},
		{Action: reportEnd, Keys: []string{"end"}},
	}
	for _, action := range []keys.Action{keys.Quit, keys.FocusNext, keys.FocusPrev, keys.Up, keys.Down, keys.PageUp, keys.PageDown} {
		bindings = append(bindings, scheme.Binding(action))
	}
	m := &reportViewer{sections: sections, panels: make([]reportPanel, len(sections)), theme: t, bindings: keys.NewMap(bindings...), showInactive: showInactive}
	for i, s := range sections {
		m.panels[i].title = strings.Join(strings.Fields(safeText(s.Title)), " ")
	}
	m.resize(width, height)
	return m
}

func (m *reportViewer) Init() tea.Cmd { return nil }

func (m *reportViewer) fits() bool { return m.width >= reportMinWidth && m.height >= reportMinHeight }

func (m *reportViewer) panelBudget() int { return m.height - reportFooter }
func (m *reportViewer) panelHeight() int { return min(m.panelBudget(), reportExpanded) }
func (m *reportViewer) pageRows() int    { return m.panelHeight() - reportChrome }

func (m *reportViewer) resize(width, height int) {
	m.width, m.height = width, height
	if !m.fits() {
		return
	}
	if width != m.wrappedWidth {
		for i, s := range m.sections {
			lines := reportLines(s.Lines, width-4)
			if len(lines) == 0 {
				lines = []string{"No entries."}
			}
			m.panels[i].lines = lines
		}
		m.wrappedWidth = width
	}
	for i := range m.panels {
		p := &m.panels[i]
		p.scroll.Scroll(0, len(p.lines), m.pageRows())
	}
	m.revealPanel()
}

func (m *reportViewer) revealPanel() {
	if !m.showInactive || len(m.panels) == 0 {
		return
	}
	start := m.focus * (reportCompact + 1) // one gap between cards
	stackRows := (len(m.panels)-1)*(reportCompact+1) + m.panelHeight()
	low := max(0, start+m.panelHeight()-m.panelBudget())
	high := min(start, max(0, stackRows-m.panelBudget()))
	m.stackOffset = min(max(m.stackOffset, low), high)
}

func (m *reportViewer) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.resize(msg.Width, msg.Height)
	case tea.KeyMsg:
		action, _ := m.bindings.Action(msg.String())
		if action == keys.Quit {
			m.closed = true
			return m, tea.Quit
		}
		if !m.fits() || len(m.panels) == 0 {
			return m, nil
		}
		p := &m.panels[m.focus]
		page, total := m.pageRows(), len(p.lines)
		switch action {
		case keys.FocusNext, keys.FocusPrev:
			step := 1
			if action == keys.FocusPrev {
				step = -1
			}
			m.focus = (m.focus + len(m.panels) + step) % len(m.panels)
			m.revealPanel()
		case keys.Down:
			p.scroll.Scroll(1, total, page)
		case keys.Up:
			p.scroll.Scroll(-1, total, page)
		case keys.PageDown:
			p.scroll.Scroll(page, total, page)
		case keys.PageUp:
			p.scroll.Scroll(-page, total, page)
		case reportHome:
			p.scroll.Offset = 0
		case reportEnd:
			p.scroll.Offset = max(0, total-page)
		}
	}
	return m, nil
}

func (m *reportViewer) View() string {
	if m.closed || len(m.panels) == 0 {
		return ""
	}
	quit := m.bindings.HintLabeled(keys.Quit, "close")
	if !m.fits() {
		return ansi.Truncate("Resize terminal · "+quit.Key+" "+quit.Label, max(0, m.width), "")
	}
	p := m.panels[m.focus]
	return m.panelView() + "\n" + m.position(p) + "\n" + m.hints(quit.Key, len(p.lines) > m.pageRows())
}

// An inactive preview always starts at its first row. Its saved offset only
// applies when focused, so shrinking a panel never changes its scroll state.
func (m *reportViewer) renderPanel(p reportPanel, height, offset int, focused bool) string {
	frame := layout.Frame{Width: m.width, Focused: focused, UI: m.theme.scope}
	body := make([]string, height-reportChrome+1) // first row is a gap below the title
	copy(body[1:], p.lines[offset:])
	return m.theme.shade(frame.CellBox(p.title, body...), neutral)
}

func (m *reportViewer) panelView() string {
	if !m.showInactive {
		p := m.panels[m.focus]
		return m.renderPanel(p, m.panelHeight(), p.scroll.Offset, true)
	}
	var rows []string
	first, last := m.stackOffset, m.stackOffset+m.panelBudget()
	start := 0
	for i, p := range m.panels {
		if start >= last {
			break
		}
		height, offset := reportCompact, 0
		if i == m.focus {
			height, offset = m.panelHeight(), p.scroll.Offset
		}
		end := start + height
		if end > first {
			card := strings.Split(m.renderPanel(p, height, offset, i == m.focus), "\n")
			rows = append(rows, card[max(first-start, 0):min(last-start, height)]...)
		}
		if i+1 < len(m.panels) && end >= first && end < last {
			rows = append(rows, "")
		}
		start = end + 1
	}
	return strings.Join(rows, "\n")
}

func (m *reportViewer) position(p reportPanel) string {
	th := m.theme.scope.Theme
	label := th.Accent.Render(fmt.Sprintf("Panel %d/%d", m.focus+1, len(m.panels)))
	if total, page := len(p.lines), m.pageRows(); total > page {
		start, end := p.scroll.Offset, p.scroll.Offset+page
		directions := ""
		if start > 0 {
			directions += "↑"
		}
		if end < total {
			directions += "↓"
		}
		label += th.Dim.Render(fmt.Sprintf(" · %d–%d/%d ", start+1, end, total)) + th.Accent.Render(directions)
	}
	return ansi.Truncate(label, m.width, "…")
}

func (m *reportViewer) hints(quit string, scroll bool) string {
	key := m.theme.keyHint
	for _, mode := range []struct {
		tab, scrollLabel string
		page             bool
	}{
		{"Tab/⇧Tab", "scroll", true},
		{"Tab/⇧Tab", "scroll", false},
		{"Tab", "scroll", false},
		{"Tab", "", false},
	} {
		parts := []string{key(quit, "close")}
		if len(m.panels) > 1 {
			parts = append(parts, key(mode.tab, "panel"))
		}
		if scroll {
			parts = append(parts, key("↑↓", mode.scrollLabel))
			if mode.page {
				parts = append(parts, key("PgUp/PgDn", "page"))
			}
		}
		if line := strings.Join(parts, "  "); ansi.StringWidth(line) <= m.width {
			return line
		}
	}
	return key(quit, "close")
}

func reportLines(lines []string, width int) []string {
	var body []string
	for _, line := range lines {
		line = strings.ReplaceAll(safeText(line), "\t", "    ")
		body = append(body, strings.Split(ansi.Hardwrap(line, width, true), "\n")...)
	}
	return body
}
