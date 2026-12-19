package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/codyconfer/pockit/data"
	"github.com/codyconfer/pockit/internal/config"
	uiadapter "github.com/codyconfer/pockit/internal/ui"
	"github.com/spf13/cobra"
)

func newConfigCommand() *cobra.Command {
	var clear bool
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage configuration",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return result(runConfig("", clear, "", false, false, false, cmd.OutOrStdout(), cmd.ErrOrStderr()))
		},
	}
	cmd.Flags().BoolVar(&clear, "clear", false, "restore bundled default configuration")
	cmd.AddCommand(newConfigAction("init", "Install default configuration"), newConfigAction("schema", "Export the catalog schema"), &cobra.Command{
		Use: "pi", Short: "Edit Pi settings", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return result(runEditPi(cmd.ErrOrStderr()))
		},
	})
	return cmd
}

func newConfigAction(name, short string) *cobra.Command {
	var overwrite, machine, plain bool
	var output string
	cmd := &cobra.Command{
		Use: name, Short: short, Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return result(runConfig(name, false, output, overwrite, machine, plain, cmd.OutOrStdout(), cmd.ErrOrStderr()))
		},
	}
	bindOutputFlags(cmd, &machine, &plain)
	cmd.Flags().BoolVar(&overwrite, "overwrite", false, "replace existing regular files")
	if name == "schema" {
		cmd.Flags().StringVar(&output, "out", "", "write schema to a file instead of stdout")
	}
	return cmd
}

func runEditPi(errOut io.Writer) int {
	piDefaults := func() ([]byte, error) { return config.PiDefaults() }
	if err := editPrivateJSON(config.PiPath, piDefaults, "Pi settings"); err != nil {
		uiadapter.Warning(errOut, fmt.Sprintf("edit Pi settings: %v", err), false)
		return Partial
	}
	return Success
}

func runConfig(command string, clear bool, output string, overwrite, machine, plain bool, out, errOut io.Writer) int {
	if command == "" && clear {
		paths, err := config.Install(true)
		if err != nil {
			uiadapter.Warning(errOut, err.Error(), false)
			return Partial
		}
		fmt.Fprintf(out, "Restored default config at %s\n", paths[0])
		return Success
	}
	if command == "" {
		editor := strings.Fields(os.Getenv("EDITOR"))
		if len(editor) == 0 {
			fmt.Fprintln(errOut, "EDITOR is not set; set it to your preferred text editor")
			return Invalid
		}
		path, err := config.ConfigPath()
		if err == nil {
			if _, statErr := os.Stat(path); os.IsNotExist(statErr) {
				_, err = config.Install(false)
			} else {
				err = statErr
			}
		}
		if err == nil {
			if skillsPath, pathErr := config.SkillsPath(); pathErr != nil {
				err = pathErr
			} else if _, statErr := os.Stat(skillsPath); os.IsNotExist(statErr) {
				err = writePrivateDefault(skillsPath, data.Skills)
			} else {
				err = statErr
			}
		}
		if err == nil {
			if piPath, pathErr := config.PiPath(); pathErr != nil {
				err = pathErr
			} else if _, statErr := os.Stat(piPath); os.IsNotExist(statErr) {
				if body, defaultErr := config.PiDefaults(); defaultErr != nil {
					err = defaultErr
				} else {
					err = writePrivateDefault(piPath, body)
				}
			} else {
				err = statErr
			}
		}
		if err == nil {
			cmd := exec.Command(editor[0], append(editor[1:], path)...)
			cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
			err = cmd.Run()
		}
		if err != nil {
			uiadapter.Warning(errOut, fmt.Sprintf("edit config: %v", err), false)
			return Partial
		}
		return Success
	}
	fail := func(err error) int {
		uiadapter.Warning(errOut, err.Error(), plain || machine)
		if errors.Is(err, config.ErrRefused) {
			return Refused
		}
		return Partial
	}
	var paths []string
	if command == "schema" {
		if output == "" {
			if _, err := out.Write(data.Schema); err != nil {
				return fail(err)
			}
			return Success
		}
		if err := config.ExportSchema(output, overwrite); err != nil {
			return fail(err)
		}
		paths = []string{output}
	} else if command == "init" {
		var err error
		paths, err = config.Install(overwrite)
		if err != nil {
			return fail(err)
		}
	} else {
		uiadapter.Warning(errOut, "unknown config command", true)
		return Invalid
	}
	if machine {
		if err := json.NewEncoder(out).Encode(map[string]any{"version": 1, "ok": true, "paths": paths}); err != nil {
			return fail(err)
		}
	} else if err := uiadapter.WritePanel(out, "POCKIT · Configuration", paths, plain); err != nil {
		return fail(err)
	}
	return Success
}
