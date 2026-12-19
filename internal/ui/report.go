package ui

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"
	"github.com/codyconfer/viewkit/keys"
	"github.com/codyconfer/viewkit/layout"
	viewui "github.com/codyconfer/viewkit/ui"
)

const (
	reportMinWidth  = 28
	reportMinHeight = 8
)

// ReportSection is a titled, scrollable panel of untrusted display text.
type ReportSection struct {
	Title string
	Lines []string
}

// ReportSize enables the viewer only for terminal pairs with room for the
// panel and its controls. It never opens /dev/tty for redirected input.
func ReportSize(in io.Reader, out io.Writer, plain bool) (width, height int, ok bool) {
	input, inputOK := in.(*os.File)
	output, outputOK := out.(*os.File)
	if plain || !inputOK || input == nil || !outputOK || output == nil || !isTerminal(input) || !isTerminal(output) {
		return 0, 0, false
	}
	width, height, err := term.GetSize(output.Fd())
	return min(width, 100), height, err == nil && width >= reportMinWidth && height >= reportMinHeight
}

// BrowseReport temporarily owns the terminal below the printed report summary.
// Like a pager, dismissing the viewer does not change the command's result.
func BrowseReport(ctx context.Context, in io.Reader, out io.Writer, sections []ReportSection, width, height int) error {
	if len(sections) == 0 || ctx.Err() != nil {
		return nil
	}
	m := newReportViewer(sections, width, height, ColorEnabled(out, false))
	_, err := tea.NewProgram(m, tea.WithInput(in), tea.WithOutput(out), tea.WithContext(ctx), tea.WithoutSignalHandler()).Run()
	if ctx.Err() != nil {
		return nil
	}
	return err
}

type reportViewer struct {
	sections      []ReportSection
	scroll        []layout.ScrollState
	focus         int
	width, height int
	lines         []string
	ui            *viewui.Scope
	bindings      *keys.Map
	color, closed bool
}

func newReportViewer(sections []ReportSection, width, height int, color bool) *reportViewer {
	scope := viewui.Default()
	scheme := scope.Keys.With(keys.Binding{Action: keys.Quit, Keys: []string{"q", "esc", "ctrl+c"}, Glyph: "q"})
	var bindings []keys.Binding
	for _, action := range []keys.Action{keys.Quit, keys.FocusNext, keys.FocusPrev, keys.Up, keys.Down, keys.PageUp, keys.PageDown} {
		bindings = append(bindings, scheme.Binding(action))
	}
	m := &reportViewer{sections: sections, scroll: make([]layout.ScrollState, len(sections)), ui: scope, bindings: keys.NewMap(bindings...), color: color}
	m.resize(width, height)
	return m
}

func (m *reportViewer) Init() tea.Cmd { return nil }

func (m *reportViewer) fits() bool { return m.width >= reportMinWidth && m.height >= reportMinHeight }

// Reserve one row below the viewer so the renderer never needs to scroll
// previously printed output to make its cursor movements fit.
func (m *reportViewer) panelHeight() int { return min(m.height-3, 20) }

func (m *reportViewer) pageRows() int {
	rows := m.panelHeight() - 3 // title and borders
	if len(m.lines) > rows {
		rows-- // leave room for the scroll range inside the panel
	}
	return rows
}

func (m *reportViewer) resize(width, height int) {
	width = min(width, 100)
	if width != m.width {
		clear(m.scroll) // offsets are physical lines at the old width
		m.lines = nil
	}
	m.width, m.height = width, height
	m.reflow()
}

func (m *reportViewer) reflow() {
	if !m.fits() {
		return
	}
	if m.lines == nil {
		m.lines = wrapPanelLines(m.sections[m.focus].Lines, m.width-4)
		if len(m.lines) == 0 {
			m.lines = []string{"No entries."}
		}
	}
	m.scroll[m.focus].Scroll(0, len(m.lines), m.pageRows())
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
		if !m.fits() {
			return m, nil
		}
		page := m.pageRows()
		switch action {
		case keys.FocusNext, keys.FocusPrev:
			step := 1
			if action == keys.FocusPrev {
				step = -1
			}
			m.focus = (m.focus + len(m.sections) + step) % len(m.sections)
			m.lines = nil
			m.reflow()
		case keys.Down:
			m.scroll[m.focus].Scroll(1, len(m.lines), page)
		case keys.Up:
			m.scroll[m.focus].Scroll(-1, len(m.lines), page)
		case keys.PageDown:
			m.scroll[m.focus].Scroll(page, len(m.lines), page)
		case keys.PageUp:
			m.scroll[m.focus].Scroll(-page, len(m.lines), page)
		}
	}
	return m, nil
}

func (m *reportViewer) View() string {
	if m.closed {
		return ""
	}
	quit := m.bindings.HintLabeled(keys.Quit, "close")
	if !m.fits() {
		return ansi.Truncate("Resize terminal · "+quit.Key+" "+quit.Label, max(0, m.width), "")
	}
	frame := layout.Frame{Width: m.width, Height: m.panelHeight(), Focused: true, UI: m.ui}
	title := strings.Join(strings.Fields(Safe(m.sections[m.focus].Title)), " ")
	body := m.lines
	scrollable := len(body) > m.pageRows()
	if scrollable {
		start := m.scroll[m.focus].Offset
		end := start + m.pageRows()
		body = append([]string{}, body[start:end]...)
		body = append(body, fmt.Sprintf("↕ %d–%d of %d", start+1, end, len(m.lines)))
	}
	panel := frame.CellBox(title, body...)
	position := fmt.Sprintf("Panel %d/%d", m.focus+1, len(m.sections))
	hints := []string{quit.Key + " " + quit.Label}
	if len(m.sections) > 1 {
		hint := m.bindings.HintLabeled(keys.FocusNext, "panel")
		hints = append(hints, hint.Key+" "+hint.Label)
	}
	if scrollable {
		hints = append(hints, "↑/↓ scroll")
	}
	if !m.color {
		panel = ansi.Strip(panel)
	}
	return panel + "\n" + position + "\n" + ansi.Truncate(strings.Join(hints, " · "), m.width, "")
}
