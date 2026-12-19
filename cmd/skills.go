package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/codyconfer/pockit/internal/skills"
	uiadapter "github.com/codyconfer/pockit/internal/ui"
	"github.com/spf13/cobra"
)

func newSkillsCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "skills", Short: "Generate and manage skills", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		return editSkillDefinitions()
	}}
	cmd.AddCommand(newGenerateCommand())
	for _, subcommand := range newSkillManagementCommand().Commands() {
		cmd.AddCommand(subcommand)
	}
	return cmd
}

func newGenerateCommand() *cobra.Command {
	var in inputFlags
	var opts skills.Options
	var install, machine, plain, showInactive bool
	cmd := &cobra.Command{
		Use: "generate", Short: "Generate skill bundles", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			o := commandOutput{in: cmd.InOrStdin(), out: cmd.OutOrStdout(), errOut: cmd.ErrOrStderr(), title: "skills", machine: machine, plain: plain, showInactive: showInactive}
			return result(runGenerate(cmd.Context(), in, opts, install, cmd.Flags().Changed("package-name"), cmd.Flags().Changed("package-version"), &o))
		},
	}
	in.bindCobra(cmd)
	bindOutputFlags(cmd, &machine, &plain)
	flags := cmd.Flags()
	flags.BoolVar(&showInactive, "show-inactive-panels", false, "show compact previews of inactive report panels")
	flags.StringVar(&opts.Out, "out", "", "output directory (default: ./skills, or user data directory with --pi-extension; required for --check)")
	flags.BoolVar(&opts.PiExtension, "pi-extension", false, "include a Pi extension package and installation instructions")
	flags.StringVar(&opts.PackageName, "package-name", "", "package name (default: "+skills.DefaultPackageName+"; requires --pi-extension)")
	flags.StringVar(&opts.PackageVersion, "package-version", "", "package SemVer (default: "+skills.DefaultPackageVersion+"; requires --pi-extension)")
	flags.BoolVar(&install, "install", false, "install the generated Pi package for the current user")
	flags.BoolVar(&opts.DryRun, "dry-run", false, "preview without writing")
	flags.BoolVar(&opts.Check, "check", false, "check cached inputs against output without writing; exit 4 if rebuild needed")
	flags.BoolVar(&opts.Overwrite, "overwrite", false, "permit replacing generated artifacts")
	return cmd
}

func runGenerate(ctx context.Context, in inputFlags, opts skills.Options, install, nameSet, versionSet bool, o *commandOutput) int {
	adapter, err := skills.PackageAdapterFor(opts)
	if err != nil {
		return o.fail(err, Invalid)
	}
	pkg, err := newPackageOutput(adapter)
	if err != nil {
		return o.fail(err, Invalid)
	}
	if nameSet {
		if pkg == nil {
			return o.fail(fmt.Errorf("--package-name requires --pi-extension"), Invalid)
		}
		if err := skills.ValidatePackageName(opts.PackageName); err != nil {
			return o.fail(err, Invalid)
		}
	}
	if versionSet {
		if pkg == nil {
			return o.fail(fmt.Errorf("--package-version requires --pi-extension"), Invalid)
		}
		if err := skills.ValidatePackageVersion(opts.PackageVersion); err != nil {
			return o.fail(err, Invalid)
		}
	}
	if pkg != nil && nameSet {
		if err := pkg.ValidateName(opts.PackageName); err != nil {
			return o.fail(err, Invalid)
		}
	}
	if opts.Check && opts.Out == "" {
		return o.fail(fmt.Errorf("--out is required with --check"), Invalid)
	}
	if install && (pkg == nil || opts.DryRun || opts.Check) {
		return o.fail(fmt.Errorf("--install requires --pi-extension and cannot be combined with --dry-run or --check"), Invalid)
	}
	if opts.Check && (opts.DryRun || opts.Overwrite) {
		return o.fail(fmt.Errorf("--check cannot be combined with --dry-run or --overwrite"), Invalid)
	}
	// Print directory diagnostics before starting the terminal progress line.
	if opts.Out == "" {
		opts.Out, err = defaultBundleDir(pkg)
		if err != nil {
			return o.fail(fmt.Errorf("resolve output directory: %w", err), Partial)
		}
		if err := o.diagnosticPanel("POCKIT · Output", []string{"Output directory: " + opts.Out}); err != nil {
			return o.fail(err, Partial)
		}
	}
	o.start()
	session, plan, err := in.plan()
	if err != nil {
		return o.fail(err, Invalid)
	}
	if o.progress != nil {
		opts.Progress = o.progress.Update
	}
	r, err := skills.Generate(ctx, plan, session.Store, session.Skills(in.skill), opts)
	if err != nil && !o.machine {
		o.outputOK(o.finish(false))
	} else if !o.outputOK(emitGeneration(o, r, opts.Check)) {
		return Partial
	}
	if err != nil {
		o.warn(err.Error())
		if errors.Is(err, skills.ErrRefused) {
			return Refused
		}
		return Partial
	}
	if r.Installation != nil && pkg != nil {
		title := "POCKIT · " + pkg.Host()
		if install {
			message, err := pkg.install(ctx, opts.Out, opts.PackageName, opts.Overwrite, r.Installation, o.errOut)
			if err != nil {
				o.warn(pkg.Host() + " installation failed (generated files remain available): " + err.Error())
				if errors.Is(err, skills.ErrRefused) {
					return Refused
				}
				return Partial
			}
			if err := o.diagnosticPanel(title, []string{message}); err != nil {
				return o.fail(err, Partial)
			}
		} else if err := o.diagnosticPanel(title, pkg.instructions(r.Installation)); err != nil {
			return o.fail(err, Partial)
		}
	}
	o.browse(ctx, r)
	if r.NeedsRebuild {
		return Partial
	}
	if r.Failed > 0 {
		if o.machine {
			o.warn("generation contains unavailable or unsupported mappings; inspect reported results")
		}
		return Partial
	}
	return Success
}

func defaultBundleDir(pkg *packageOutput) (string, error) {
	if pkg == nil {
		return filepath.Abs("skills")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dataDir := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(dataDir) {
		dataDir = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(dataDir, "pockit", string(pkg.Type())), nil
}

func emitGeneration(o *commandOutput, report skills.Report, check bool) error {
	err := o.emit(report, report.Failed == 0 && !report.NeedsRebuild)
	if o.machine {
		return err
	}
	if check && err == nil {
		message := "Bundle is up to date with current cached inputs."
		if report.NeedsRebuild {
			message = "Rebuild needed: bundled output differs from current cached inputs."
		}
		err = uiadapter.WritePanel(o.out, "POCKIT · Bundle check", []string{message}, o.plain)
	}
	for _, result := range report.Results {
		if result.Status == "failure" {
			o.warn(result.Skill + " / " + result.ID + ": " + result.Detail)
		}
	}
	return err
}
