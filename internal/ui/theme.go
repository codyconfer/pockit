package ui

import (
	"io"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/codyconfer/viewkit/theme"
	viewui "github.com/codyconfer/viewkit/ui"
	"github.com/muesli/termenv"
)

// PRMap's palette: pale blue headings, slate report cards, and workflow fills
// that show status without relying on the color of the text alone.
var palette = theme.Palette{
	Accent: "153", Border: "110", Muted: "250", Text: "252", Selected: "67",
	Success: "151", Warning: "223", Failure: "217", Info: "153",
	Series2: "146", Series3: "182", Bg: "23",
}

type panelTone uint8

const (
	neutral panelTone = iota
	working
	complete
	review
)

type terminalTheme struct {
	scope   *viewui.Scope
	key     lipgloss.Style
	warning lipgloss.Style
	color   bool
}

func newTerminalTheme(color bool) terminalTheme {
	r := lipgloss.NewRenderer(io.Discard)
	profile := termenv.Ascii
	if color {
		profile = termenv.ANSI256
	}
	r.SetColorProfile(profile)
	scope := viewui.Default()
	th := theme.New(palette)
	th.Accent = th.Accent.Renderer(r)
	th.Dim = th.Dim.Renderer(r)
	th.Can = th.Can.Renderer(r)
	th.Panel = th.Panel.Renderer(r)
	th.PanelFocus = th.PanelFocus.Renderer(r)
	th.PanelTitle = th.PanelTitle.Renderer(r)
	scope.Theme = th
	return terminalTheme{
		scope: scope, color: color,
		key:     r.NewStyle().Bold(true).Foreground(palette.Text).Background(palette.Bg),
		warning: r.NewStyle().Bold(true).Foreground(palette.Warning),
	}
}

func (t terminalTheme) emphasis(tone panelTone) lipgloss.Style {
	switch tone {
	case complete:
		return t.scope.Theme.Can.Bold(true)
	case review:
		return t.warning
	default:
		return t.scope.Theme.Accent
	}
}

func (t terminalTheme) keyHint(key, label string) string {
	if t.color {
		key = t.key.Render(" " + key + " ")
	} else {
		key = "[" + key + "]"
	}
	if label != "" {
		key += t.scope.Theme.Dim.Render(" " + label)
	}
	return key
}

// shade paints ViewKit's rendered rows, including borders and padding. Only
// application-generated SGR reaches this function; Lip Gloss closes spans with
// a full reset, so reapply the surface immediately after those resets.
func (t terminalTheme) shade(box string, tone panelTone) string {
	if !t.color {
		return box
	}
	bg := "2;36;46;59" // #242e3b, shared by reports and summaries
	switch tone {
	case working:
		bg = "5;23" // deep teal
	case complete:
		bg = "5;22" // forest
	case review:
		bg = "5;58" // dark olive
	}
	base := "\x1b[38;5;" + string(palette.Text) + ";48;" + bg + "m"
	const reset = "\x1b[0m"
	rows := strings.Split(box, "\n")
	for i, row := range rows {
		rows[i] = base + strings.ReplaceAll(strings.TrimSuffix(row, reset), reset, reset+base) + reset
	}
	return strings.Join(rows, "\n")
}
