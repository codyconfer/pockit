package cli

import (
	"context"
	"fmt"
	"io"
	"os"
)

const (
	Success = 0
	Invalid = 2
	Refused = 3
	Partial = 4
)
const usage = `PocKit: offline catalog and role-based skill bundles
Usage (flags follow the command):
  pockit config [--clear]
  pockit config init [--overwrite] [--json]
  pockit config schema [--out FILE] [--overwrite]
  pockit pi reset-plan [--out FILE] [--extension PACKAGE] [--skills BUNDLE]
  pockit pi reset-apply --plan FILE
  pockit input --sources FILE --roles FILE [--out DIR] [--pi-extension] [--json]
  pockit sources kinds [--json]
  pockit sources validate|plan|fetch [--role ROLE] [--json]
  pockit skills generate [--out DIR] [--role ROLE] [--dry-run] [--check] [--overwrite] [--pi-extension] [--package-name NAME] [--package-version SEMVER] [--install] [--json]
Output: inline ViewKit panels on terminals; --json for automation; --plain for plain text
Inputs: --catalog FILE (--sources FILE) --schema FILE --inheritance FILE (--roles FILE) --cache DIR
Defaults: user config pockit/config.json (sources and roles), then embedded inputs.
Fetch: --concurrency 8 --timeout 30s --max-bytes 8388608 --refresh
Only sources fetch accesses remote content.
`

func Run(ctx context.Context, args []string, out, errOut io.Writer) int {
	return RunWithInput(ctx, args, os.Stdin, out, errOut)
}

func RunWithInput(ctx context.Context, args []string, inputReader io.Reader, out, errOut io.Writer) int {
	if len(args) == 0 || args[0] == "--help" || args[0] == "help" || args[0] == "-h" {
		fmt.Fprint(out, usage)
		return Success
	}
	switch args[0] {
	case "config":
		return runConfig(args[1:], out, errOut)
	case "pi":
		return runPi(ctx, args[1:], inputReader, out, errOut)
	case "input":
		// Ad hoc inputs use the skills generation pipeline with explicit sources and roles.
		return runGenerate(ctx, args[1:], true, out, errOut)
	}
	if len(args) < 2 {
		fmt.Fprint(errOut, usage)
		return Invalid
	}
	group, command, rest := args[0], args[1], args[2:]
	switch {
	case group == "sources":
		return runSources(ctx, command, rest, out, errOut)
	case group == "skills" && command == "generate":
		return runGenerate(ctx, rest, false, out, errOut)
	default:
		return unknownCommand(rest, out, errOut)
	}
}

// Unknown subcommands honor JSON mode without parsing any other flags.
func unknownCommand(args []string, out, errOut io.Writer) int {
	return newCommandOutput("", args, out, errOut).fail(fmt.Errorf("unknown command"), Invalid)
}
