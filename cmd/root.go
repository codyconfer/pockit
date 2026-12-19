package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

const (
	Success = 0
	Invalid = 2
	Refused = 3
	Partial = 4
)

func newRoot() *cobra.Command {
	root := &cobra.Command{
		Use:           "pockit",
		Short:         "Offline catalog and role-based skill bundles",
		Long:          "PocKit: offline catalog and role-based skill bundles.\nOnly sources fetch accesses remote content.",
		SilenceErrors: true,
		SilenceUsage:  true,
		Args:          cobra.NoArgs,
		RunE:          func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	root.CompletionOptions.DisableDefaultCmd = true
	root.AddCommand(newConfigCommand(), newPiCommand(), newSourcesCommand(), newSkillsCommand(), newGenerateCommand("input", "Generate from explicit input files", true))
	return root
}

func commandGroup(name, short string) *cobra.Command {
	return &cobra.Command{
		Use: name, Short: short, Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return fmt.Errorf("%s requires a subcommand; see %s --help", name, cmd.CommandPath())
		},
	}
}

func Run(ctx context.Context, args []string, out, errOut io.Writer) int {
	return RunWithInput(ctx, args, os.Stdin, out, errOut)
}

func RunWithInput(ctx context.Context, args []string, in io.Reader, out, errOut io.Writer) int {
	root := newRoot()
	root.SetIn(in)
	root.SetOut(out)
	root.SetErr(errOut)
	// A nil argument slice would make Cobra read the process arguments.
	root.SetArgs(append([]string{}, args...))
	var parsingFailed bool
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		parsingFailed = true
		return err
	})
	cmd, err := root.ExecuteContextC(ctx)
	if err == nil {
		return Success
	}
	var status exitStatus
	if errors.As(err, &status) {
		return int(status)
	}
	machine, _ := cmd.Flags().GetBool("json")
	plain, _ := cmd.Flags().GetBool("plain")
	if parsingFailed {
		machine, plain = earlyOutputMode(cmd, args)
	}
	o := commandOutput{out: out, errOut: errOut, machine: machine, plain: plain}
	return o.fail(err, Invalid)
}

// Handlers already report operational errors; only carry their exit status to main.
type exitStatus int

func (exitStatus) Error() string { return "command did not complete successfully" }

func result(code int) error {
	if code == Success {
		return nil
	}
	return exitStatus(code)
}

// Cobra can fail before reaching the output flags. Only recover the requested
// error format here; Cobra still owns flag parsing and validation.
func earlyOutputMode(cmd *cobra.Command, args []string) (machine, plain bool) {
	flags := cmd.Flags()
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			break
		}
		if !strings.HasPrefix(arg, "--") {
			continue
		}
		name, value, hasValue := strings.Cut(arg[2:], "=")
		switch name {
		case "json", "plain":
			if !hasValue {
				value = "true"
			}
			if enabled, err := strconv.ParseBool(value); err == nil {
				if name == "json" {
					machine = enabled
				} else {
					plain = enabled
				}
			}
		default:
			if flag := flags.Lookup(name); !hasValue && flag != nil && flag.NoOptDefVal == "" {
				i++ // A known string or numeric flag consumes the next token.
			}
		}
	}
	return machine, plain
}

func bindOutputFlags(cmd *cobra.Command, machine, plain *bool) {
	cmd.Flags().BoolVar(machine, "json", false, "stable machine-readable JSON instead of styled output")
	cmd.Flags().BoolVar(plain, "plain", false, "plain text without panels or terminal control sequences")
}
