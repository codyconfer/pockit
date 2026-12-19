package ui

import (
	"fmt"
	"io"
	"strings"

	"github.com/codyconfer/viewkit/deck"
	"github.com/codyconfer/viewkit/panels"
	"github.com/codyconfer/viewkit/theme"
)

// Progress translates command progress into either a ViewKit workflow panel
// or the stable, line-oriented CLI transcript.
type Progress struct {
	out         io.Writer
	title       string
	inline      *deck.Inline
	live        bool
	tone        panelTone
	done, total int
	err         error
}

func NewProgress(in io.Reader, out io.Writer, title string, plain bool) *Progress {
	p := &Progress{out: out, title: title, tone: working, total: 1}
	if PanelsEnabled(out, plain) {
		p.live = terminalInput(in)
		p.inline = newInline(in, out, !p.live, p.inlineStyle())
	}
	if p.live {
		p.drawPanel("Working")
	}
	return p
}

func (p *Progress) Update(done, total int) {
	p.done, p.total = done, total
	if p.live {
		p.drawPanel("Working")
	}
}

func (p *Progress) Finish(success bool) error {
	status := "Incomplete"
	p.tone = review
	if success {
		status = "Complete"
		p.tone = complete
		p.done, p.total = 1, 1
	}
	if p.inline != nil {
		p.drawPanel(status)
		p.inline.Release()
		return p.err
	}
	percent := p.percent()
	_, p.err = fmt.Fprintf(p.out, "%s [%s%s] %3d%%\n", safeText(p.title), strings.Repeat("=", percent/5), strings.Repeat(" ", 20-percent/5), percent)
	return p.err
}

func (p *Progress) percent() int {
	if p.total <= 0 {
		return 0
	}
	return min(100, max(0, p.done*100/p.total))
}

func (p *Progress) drawPanel(status string) {
	if p.err == nil {
		p.err = p.inline.Panel("POCKIT · "+p.title, fmt.Sprintf("%s · %d%%", status, p.percent()))
	}
}

func (p *Progress) inlineStyle() inlineStyle {
	return inlineStyle{tone: func() panelTone { return p.tone }, meter: p.meter}
}

func (p *Progress) meter(panelWidth int, th theme.Theme) string {
	width := min(panels.MeterWidth(panelWidth, 28), max(0, panelWidth-6))
	return panels.Meter(th, float64(p.percent())/100, width)
}

func Warning(out io.Writer, message string, plain bool) {
	_ = writePanel(out, "POCKIT · Warning", []string{"warning: " + message}, plain, review)
}
