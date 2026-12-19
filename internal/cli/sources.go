package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/codyconfer/pockit/internal/fetching"
	"github.com/codyconfer/pockit/internal/sourcekind"
	uiadapter "github.com/codyconfer/pockit/internal/ui"
)

func runSources(ctx context.Context, command string, args []string, out, errOut io.Writer) int {
	switch command {
	case "kinds":
		return listKinds(args, out, errOut)
	case "validate", "plan", "fetch":
	default:
		return unknownCommand(args, out, errOut)
	}

	o := newCommandOutput("sources / "+command, args, out, errOut)
	var in inputFlags
	f := newCommandFlags(&in, o)
	var opts fetching.Options
	if command == "fetch" {
		f.IntVar(&opts.Concurrency, "concurrency", fetching.MaxConcurrency, "workers (1..8)")
		f.DurationVar(&opts.Timeout, "timeout", 30*time.Second, "per-source request timeout")
		f.Int64Var(&opts.MaxBytes, "max-bytes", 8<<20, "maximum bytes per response")
		f.BoolVar(&opts.Refresh, "refresh", false, "explicitly recollect cached successes")
	}
	if ok, code := f.parse(args, o); !ok {
		return code
	}
	if command == "fetch" && (opts.Concurrency < 1 || opts.Concurrency > fetching.MaxConcurrency || opts.Timeout <= 0 || opts.MaxBytes <= 0) {
		return o.fail(fmt.Errorf("fetch bounds must be positive; concurrency must be 1..8"), Invalid)
	}
	o.start()
	session, plan, err := in.plan()
	if err != nil {
		return o.fail(err, Invalid)
	}
	switch command {
	case "validate":
		if !o.outputOK(o.emit(map[string]any{"version": 1, "ok": true, "roles": session.Service.Catalog.Names(), "unique_sources": len(plan.Entries)}, true)) {
			return Partial
		}
	case "plan":
		if !o.outputOK(o.emit(plan, true)) {
			return Partial
		}
	case "fetch":
		if o.progress != nil {
			opts.Progress = o.progress.Update
		}
		r := fetching.New(session.Store, opts).Collect(ctx, plan)
		outErr := o.emit(r, r.Failed == 0 && ctx.Err() == nil)
		if !o.machine {
			for _, outcome := range r.Outcomes {
				if outcome.Outcome == "failure" {
					o.warn(outcome.ID + ": " + outcome.Detail)
				}
			}
		}
		if !o.outputOK(outErr) {
			return Partial
		}
		if r.Failed > 0 || ctx.Err() != nil {
			if o.machine {
				o.warn("collection contains failures; inspect reported outcomes")
			}
			if ctx.Err() != nil {
				o.warn(ctx.Err().Error())
			}
			return Partial
		}
	}
	return Success
}

func listKinds(args []string, out, errOut io.Writer) int {
	machine := false
	for _, arg := range args {
		if arg != "--json" {
			uiadapter.Warning(errOut, "sources kinds accepts only --json", true)
			return Invalid
		}
		machine = true
	}
	kinds := sourcekind.Kinds()
	if machine {
		if err := json.NewEncoder(out).Encode(kinds); err != nil {
			uiadapter.Warning(errOut, "output write failed", true)
			return Partial
		}
		return Success
	}
	for _, kind := range kinds {
		if _, err := fmt.Fprintln(out, kind); err != nil {
			uiadapter.Warning(errOut, "output write failed", true)
			return Partial
		}
	}
	return Success
}
