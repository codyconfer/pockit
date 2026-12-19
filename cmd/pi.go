package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/codyconfer/pockit/internal/config"
	piSetup "github.com/codyconfer/pockit/internal/setup/pi"
	uiadapter "github.com/codyconfer/pockit/internal/ui"
	"github.com/spf13/cobra"
)

func newPiCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use: "pi", Short: "Manage Pi setup", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.AddCommand(newResetPlanCommand(), newResetApplyCommand())
	return cmd
}

func newResetPlanCommand() *cobra.Command {
	var planPath, skillPath string
	var extensions []string
	cmd := &cobra.Command{
		Use: "reset-plan", Short: "Create a guarded Pi reset plan", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			for _, extension := range extensions {
				if strings.TrimSpace(extension) == "" {
					return errors.New("extension cannot be empty")
				}
			}
			return result(runPi(cmd.Context(), "reset-plan", planPath, skillPath, extensions, cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr()))
		},
	}
	cmd.Flags().StringVar(&planPath, "out", "", "plan file output")
	cmd.Flags().StringVar(&skillPath, "skills", "", "skill package path override")
	cmd.Flags().StringArrayVar(&extensions, "extension", nil, "extension package to install; repeat to override configured extensions")
	return cmd
}

func newResetApplyCommand() *cobra.Command {
	var planPath string
	cmd := &cobra.Command{
		Use: "reset-apply", Short: "Apply a guarded Pi reset", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return result(runPi(cmd.Context(), "reset-apply", planPath, "", nil, cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr()))
		},
	}
	cmd.Flags().StringVar(&planPath, "plan", "", "plan file input")
	if err := cmd.MarkFlagRequired("plan"); err != nil {
		panic(err) // The flag is registered immediately above.
	}
	return cmd
}

func runPi(ctx context.Context, command, planPath, skillPath string, extensions []string, in io.Reader, out, errOut io.Writer) int {
	if command == "reset-plan" {
		settings, err := config.LoadPi()
		if err != nil {
			uiadapter.Warning(errOut, err.Error(), true)
			return Invalid
		}
		if extensions == nil {
			extensions = settings.Extensions
		}
		if skillPath == "" {
			skillPath = settings.Skills
		}
		if planPath == "" {
			cfg, err := config.ConfigPath()
			if err != nil {
				uiadapter.Warning(errOut, err.Error(), true)
				return Partial
			}
			planPath = filepath.Join(filepath.Dir(cfg), "pi-reset-plan.json")
		}
		plan, err := piSetup.NewPlan("", extensions, skillPath)
		if err == nil {
			err = piSetup.Save(planPath, plan)
		}
		if err != nil {
			uiadapter.Warning(errOut, err.Error(), true)
			return Partial
		}
		fmt.Fprintf(out, "Plan saved to %s\nPi home: %s\nSnapshot SHA-256: %s\nThis deletes all Pi settings, sessions, packages, and state. Apply with: pockit pi reset-apply --plan %s\n", planPath, plan.PiHome, plan.Snapshot, planPath)
		return Success
	}
	if planPath == "" || skillPath != "" || extensions != nil {
		uiadapter.Warning(errOut, "reset-apply requires --plan; package overrides belong on reset-plan", true)
		return Invalid
	}
	plan, err := piSetup.Load(planPath)
	if err != nil {
		uiadapter.Warning(errOut, err.Error(), true)
		return Invalid
	}
	if err := ctx.Err(); err != nil {
		uiadapter.Warning(errOut, err.Error(), true)
		return Partial
	}
	actual, err := piSetup.Snapshot(plan.PiHome)
	if err != nil {
		uiadapter.Warning(errOut, err.Error(), true)
		return Refused
	}
	confirmed, err := piSetup.ConfirmChanged(in, out, plan.Snapshot, actual)
	if err != nil || !confirmed {
		uiadapter.Warning(errOut, "reset not confirmed; create a new plan or explicitly confirm the changed directory", true)
		return Refused
	}
	// Re-check after any prompt so changes made during confirmation cannot be silently erased.
	rechecked, err := piSetup.Snapshot(plan.PiHome)
	if err != nil || rechecked != actual {
		uiadapter.Warning(errOut, "Pi home changed during confirmation; create a new plan and try again", true)
		return Refused
	}
	if err := ctx.Err(); err != nil {
		uiadapter.Warning(errOut, err.Error(), true)
		return Partial
	}
	if err := os.RemoveAll(plan.PiHome); err != nil {
		uiadapter.Warning(errOut, "remove Pi home: "+err.Error(), true)
		return Partial
	}
	fmt.Fprintln(out, "Removed ~/.pi.")
	if err := runCommand(ctx, out, errOut, "npm", "install", "--global", "--ignore-scripts", plan.PiPackage); err != nil {
		uiadapter.Warning(errOut, "Pi install failed after reset: "+err.Error(), true)
		return Partial
	}
	for _, packageSpec := range append(plan.Extensions, plan.Skills) {
		if packageSpec == "" {
			continue
		}
		if err := runCommand(ctx, out, errOut, "pi", "install", packageSpec); err != nil {
			uiadapter.Warning(errOut, "package install failed for "+packageSpec+": "+err.Error(), true)
			return Partial
		}
	}
	fmt.Fprintln(out, "Pi and configured packages installed.")
	return Success
}

func runCommand(ctx context.Context, stdout, stderr io.Writer, name string, args ...string) error {
	var cmd *exec.Cmd
	switch name {
	case "npm":
		cmd = exec.CommandContext(ctx, "npm", args...)
	case "pi":
		cmd = exec.CommandContext(ctx, "pi", args...)
	default:
		return fmt.Errorf("unsupported installer command: %s", name)
	}
	cmd.Stdout, cmd.Stderr = stdout, stderr
	if err := cmd.Run(); err != nil {
		if errors.Is(ctx.Err(), context.Canceled) {
			return ctx.Err()
		}
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}
