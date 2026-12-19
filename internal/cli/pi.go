package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/codyconfer/pockit/internal/config"
	piSetup "github.com/codyconfer/pockit/internal/setup/pi"
	uiadapter "github.com/codyconfer/pockit/internal/ui"
)

type stringList []string

func (s *stringList) String() string { return strings.Join(*s, ",") }
func (s *stringList) Set(value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("extension cannot be empty")
	}
	*s = append(*s, value)
	return nil
}

func runPi(ctx context.Context, args []string, in io.Reader, out, errOut io.Writer) int {
	if len(args) == 0 || args[0] == "--help" || args[0] == "help" {
		fmt.Fprintln(out, "Usage: pockit pi reset-plan [--out FILE] [--extension PACKAGE] [--skills BUNDLE]\n       pockit pi reset-apply [--plan FILE]")
		return Success
	}
	command := args[0]
	if command != "reset-plan" && command != "reset-apply" {
		uiadapter.Warning(errOut, "unknown pi command", true)
		return Invalid
	}
	f := flag.NewFlagSet("pi "+command, flag.ContinueOnError)
	f.SetOutput(io.Discard)
	var planPath, skillPath string
	var extensions stringList
	f.StringVar(&planPath, "out", "", "plan file output (reset-plan)")
	f.StringVar(&planPath, "plan", "", "plan file input (reset-apply)")
	f.StringVar(&skillPath, "skills", "", "skill package path override")
	f.Var(&extensions, "extension", "extension package to install; repeat to override configured extensions")
	if err := f.Parse(args[1:]); err != nil || f.NArg() != 0 {
		uiadapter.Warning(errOut, "invalid Pi reset options", true)
		return Invalid
	}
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
