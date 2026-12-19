package cmd

import (
	"context"
	"encoding/json"
	"io"

	uiadapter "github.com/codyconfer/pockit/internal/ui"
)

type commandOutput struct {
	in             io.Reader
	out, errOut    io.Writer
	title          string
	machine, plain bool
	showInactive   bool
	progress       *uiadapter.Progress
}

func (o *commandOutput) warn(message string) {
	uiadapter.Warning(o.errOut, message, o.plain || o.machine)
}

func (o *commandOutput) diagnosticPanel(title string, lines []string) error {
	return uiadapter.WritePanel(o.errOut, title, lines, o.plain || o.machine)
}

func (o *commandOutput) start() {
	if !o.machine {
		o.progress = uiadapter.NewProgress(o.in, o.out, o.title, o.plain)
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

func (o *commandOutput) browse(ctx context.Context, report any) {
	width, height, ok := uiadapter.ReportSize(o.in, o.out, o.plain || o.machine)
	if !ok || ctx.Err() != nil {
		return
	}
	if err := uiadapter.BrowseReport(ctx, o.in, o.out, reportSections(report), width, height, o.showInactive); err != nil {
		o.warn("report viewer: " + err.Error())
	}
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
