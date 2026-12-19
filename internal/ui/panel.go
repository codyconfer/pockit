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
	if PanelsEnabled(out, plain) {
		return newInline(nil, out, true, nil).Panel(title, lines...)
	}
	for _, line := range lines {
		if _, err := fmt.Fprintln(out, safeText(line)); err != nil {
			return err
		}
	}
	return nil
}

// newInline adapts PocKit's width and NO_COLOR policies. ViewKit owns text
// preparation, rendering and any cursor movement for these workflow panels.
func newInline(in io.Reader, out io.Writer, appendOnly bool, extra func(layout.Frame) string) *deck.Inline {
	color := colorEnabled(out)
	return deck.NewInline(deck.InlineSpec{
		Input: in, Output: out, Width: maxPanelWidth - 4, AppendOnly: appendOnly,
		Render: func(p deck.InlinePanel) string {
			f := layout.Frame{Width: p.Width}
			if extra != nil {
				p.Lines = append(p.Lines, extra(f))
			}
			return withColor(f.CellBox(strings.Join(strings.Fields(p.Title), " "), p.Lines...), color)
		},
	})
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

func withColor(text string, color bool) string {
	if !color {
		return ansi.Strip(text)
	}
	return text
}
