package cli

import (
	"encoding/json"
	"io"

	uiadapter "github.com/codyconfer/pockit/internal/ui"
)

type commandOutput struct {
	out, errOut    io.Writer
	title          string
	machine, plain bool
	progress       *uiadapter.Progress
}

func newCommandOutput(title string, args []string, out, errOut io.Writer) *commandOutput {
	o := &commandOutput{out: out, errOut: errOut, title: title}
	// Select JSON for errors even if parsing fails before reaching --json.
	for _, arg := range args {
		if arg == "--json" || arg == "--json=true" {
			o.machine = true
			break
		}
	}
	return o
}

func (o *commandOutput) warn(message string) {
	uiadapter.Warning(o.errOut, message, o.plain || o.machine)
}

func (o *commandOutput) diagnosticPanel(title string, lines []string) error {
	return uiadapter.WritePanel(o.errOut, title, lines, o.plain || o.machine)
}

func (o *commandOutput) start() {
	if !o.machine {
		o.progress = uiadapter.NewProgress(o.out, o.title, o.plain)
	}
}

func (o *commandOutput) finish(success bool) error {
	err := o.progress.Finish(success)
	o.progress = nil
	return err
}

func (o *commandOutput) emit(report any, complete bool) error {
	if o.machine {
		return json.NewEncoder(o.out).Encode(report)
	}
	if err := o.finish(complete); err != nil {
		return err
	}
	if uiadapter.PanelsEnabled(o.out, o.plain) {
		return uiadapter.WritePanel(o.out, "POCKIT · Results", reportSummary(report), o.plain)
	}
	return nil
}

func (o *commandOutput) outputOK(err error) bool {
	if err != nil {
		o.warn("output write failed")
	}
	return err == nil
}

func (o *commandOutput) fail(err error, code int) int {
	if !o.machine && o.progress != nil {
		o.outputOK(o.finish(false))
	}
	o.warn(err.Error())
	if o.machine {
		o.outputOK(o.emit(map[string]any{"version": 1, "ok": false, "error": err.Error()}, false))
	}
	return code
}
