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

func newSourcesCommand() *cobra.Command {
	cmd := commandGroup("sources", "Validate, plan, and fetch sources")
	var machine bool
	kinds := &cobra.Command{
		Use: "kinds", Short: "List supported source kinds", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return result(listKinds(machine, cmd.OutOrStdout(), cmd.ErrOrStderr()))
		},
	}
	kinds.Flags().BoolVar(&machine, "json", false, "output JSON")
	cmd.AddCommand(kinds,
		newSourceAction("validate", "Validate sources"),
		newSourceAction("plan", "Plan source collection"),
		newSourceAction("fetch", "Fetch sources"),
	)
	return cmd
}

func newSourceAction(name, short string) *cobra.Command {
	var in inputFlags
	var machine, plain bool
	var opts fetching.Options
	cmd := &cobra.Command{
		Use: name, Short: short, Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			o := commandOutput{out: cmd.OutOrStdout(), errOut: cmd.ErrOrStderr(), title: "sources / " + name, machine: machine, plain: plain}
			return result(runSources(cmd.Context(), name, in, opts, &o))
		},
	}
	in.bindCobra(cmd)
	bindOutputFlags(cmd, &machine, &plain)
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
