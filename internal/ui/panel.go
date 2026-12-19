package ui

import (
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"
	"github.com/codyconfer/viewkit/console"
	"github.com/codyconfer/viewkit/deck"
	"github.com/codyconfer/viewkit/layout"
	"github.com/codyconfer/viewkit/theme"
)

const (
	minPanelWidth = 12
	maxPanelWidth = 100
)

// PanelsEnabled keeps terminal decoration out of pipes and explicit plain output.
func PanelsEnabled(out io.Writer, plain bool) bool {
	return !plain && console.Detect(out).ANSI && terminalWidth(out) >= minPanelWidth
}

func terminalInput(in io.Reader) bool {
	file, ok := in.(*os.File)
	return ok && console.Detect(file).Terminal
}

func terminalWidth(out io.Writer) int {
	width, _, ok := terminalSize(out)
	if ok {
		return width
	}
	return 80
}

func terminalSize(out io.Writer) (width, height int, ok bool) {
	file, ok := out.(*os.File)
	if !ok || file == nil {
		return 0, 0, false
	}
	width, height, err := term.GetSize(file.Fd())
	return min(width, maxPanelWidth), height, err == nil && width > 0
}

// WritePanel appends a ViewKit panel. Plain and redirected output retain the
// caller's line-oriented format, without a panel title.
func WritePanel(out io.Writer, title string, lines []string, plain bool) error {
	return writePanel(out, title, lines, plain, neutral)
}

func writePanel(out io.Writer, title string, lines []string, plain bool, tone panelTone) error {
	if PanelsEnabled(out, plain) {
		return newInline(nil, out, true, inlineStyle{tone: func() panelTone { return tone }}).Panel(title, lines...)
	}
	for _, line := range lines {
		if _, err := fmt.Fprintln(out, safeText(line)); err != nil {
			return err
		}
	}
	return nil
}

type inlineStyle struct {
	tone  func() panelTone
	meter func(int, theme.Theme) string
}

// newInline adapts Pockit's width and NO_COLOR policies. ViewKit owns text
// preparation, layout, and any cursor movement for these workflow panels.
func newInline(in io.Reader, out io.Writer, appendOnly bool, style inlineStyle) *deck.Inline {
	t := newTerminalTheme(colorEnabled(out))
	return deck.NewInline(deck.InlineSpec{
		Input: in, Output: out, UI: t.scope, Width: maxPanelWidth - 4, AppendOnly: appendOnly,
		Render: func(p deck.InlinePanel) string {
			tone := neutral
			if style.tone != nil {
				tone = style.tone()
			}
			return renderInlinePanel(t, p, tone, style.meter)
		},
	})
}

func renderInlinePanel(t terminalTheme, p deck.InlinePanel, tone panelTone, meter func(int, theme.Theme) string) string {
	f := layout.Frame{Width: p.Width, UI: t.scope}
	lines := p.Lines
	if tone != neutral && len(lines) > 0 {
		lines = append([]string(nil), lines...)
		// Emphasize the progress status or the first row of a diagnostic.
		row, _, _ := strings.Cut(lines[0], "\n")
		lines[0] = t.emphasis(tone).Render(row) + lines[0][len(row):]
	}
	if meter != nil {
		th := f.Theme()
		th.Accent = t.emphasis(tone)
		lines = append(lines, meter(f.Width, th))
	}
	return t.shade(f.CellBox(strings.Join(strings.Fields(p.Title), " "), lines...), tone)
}

// safeText protects plain output and the report browser. deck.Inline handles
// sanitization itself for workflow panels, but exposes no standalone sanitizer.
func safeText(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, ansi.Strip(s))
}

func colorEnabled(out io.Writer) bool {
	return console.Detect(out).ANSI && os.Getenv("NO_COLOR") == ""
}
