package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/codyconfer/pockit/internal/fetching"
	"github.com/codyconfer/pockit/internal/sourcekind"
	uiadapter "github.com/codyconfer/pockit/internal/ui"
	"github.com/spf13/cobra"
)

func newKindsCommand() *cobra.Command {
	var machine bool
	kinds := &cobra.Command{
		Use: "kinds", Short: "List supported source kinds", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return result(listKinds(machine, cmd.OutOrStdout(), cmd.ErrOrStderr()))
		},
	}
	kinds.Flags().BoolVar(&machine, "json", false, "output JSON")
	return kinds
}

func newSourceAction(name, short string) *cobra.Command {
	var in inputFlags
	var machine, plain, showInactive bool
	var opts fetching.Options
	cmd := &cobra.Command{
		Use: name, Short: short, Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			o := commandOutput{in: cmd.InOrStdin(), out: cmd.OutOrStdout(), errOut: cmd.ErrOrStderr(), title: name, machine: machine, plain: plain, showInactive: showInactive}
			return result(runSources(cmd.Context(), name, in, opts, &o))
		},
	}
	in.bindCobra(cmd)
	bindOutputFlags(cmd, &machine, &plain)
	cmd.Flags().BoolVar(&showInactive, "show-inactive-panels", false, "show compact previews of inactive report panels")
	if name == "fetch" {
		flags := cmd.Flags()
		flags.IntVar(&opts.Concurrency, "concurrency", fetching.MaxConcurrency, "workers (1..8)")
		flags.DurationVar(&opts.Timeout, "timeout", 30*time.Second, "per-source request timeout")
		flags.Int64Var(&opts.MaxBytes, "max-bytes", 8<<20, "maximum bytes per response")
		flags.BoolVar(&opts.Refresh, "refresh", false, "explicitly recollect cached successes")
	}
	return cmd
}

func runSources(ctx context.Context, command string, in inputFlags, opts fetching.Options, o *commandOutput) int {
	if command != "validate" && command != "plan" && command != "fetch" {
		return o.fail(fmt.Errorf("unknown command"), Invalid)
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
		r := map[string]any{"version": 1, "ok": true, "skills": session.Service.Catalog.Names(), "unique_sources": len(plan.Entries)}
		if !o.outputOK(o.emit(r, true)) {
			return Partial
		}
		o.browse(ctx, r)
	case "plan":
		if !o.outputOK(o.emit(plan, true)) {
			return Partial
		}
		o.browse(ctx, plan)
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
		o.browse(ctx, r)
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

func listKinds(machine bool, out, errOut io.Writer) int {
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
