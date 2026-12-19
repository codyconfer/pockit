package cli

import (
	"bytes"
	"errors"
	"flag"
	"fmt"

	"github.com/codyconfer/pockit/internal/app"
	"github.com/codyconfer/pockit/internal/planning"
)

type inputFlags struct {
	inputs app.Inputs
	role   string
	cache  string
}

func (in *inputFlags) bind(f *flag.FlagSet) {
	f.StringVar(&in.inputs.Catalog, "catalog", "", "catalog input (user config, then embedded by default)")
	f.StringVar(&in.inputs.Catalog, "sources", "", "alias for --catalog")
	f.StringVar(&in.inputs.Schema, "schema", "", "schema input (embedded by default)")
	f.StringVar(&in.inputs.Inheritance, "inheritance", "", "inheritance input (user config, then embedded by default)")
	f.StringVar(&in.inputs.Inheritance, "roles", "", "alias for --inheritance")
	f.StringVar(&in.role, "role", "", "selected role; omission selects all")
	f.StringVar(&in.cache, "cache", "", "private cache outside project")
}

func (in inputFlags) plan() (*app.Session, planning.Report, error) {
	session, err := app.Open(in.inputs, in.cache)
	if err != nil {
		return nil, planning.Report{}, err
	}
	plan, err := session.Plan(in.role)
	return session, plan, err
}

type commandFlags struct {
	*flag.FlagSet
	output bytes.Buffer
}

func newCommandFlags(in *inputFlags, o *commandOutput) *commandFlags {
	f := &commandFlags{FlagSet: flag.NewFlagSet("pockit", flag.ContinueOnError)}
	f.SetOutput(&f.output)
	in.bind(f.FlagSet)
	f.BoolVar(&o.machine, "json", o.machine, "stable machine-readable JSON instead of styled output")
	f.BoolVar(&o.plain, "plain", false, "plain text without panels or terminal control sequences")
	return f
}

// parse returns whether to continue and the exit code otherwise.
func (f *commandFlags) parse(args []string, o *commandOutput) (bool, int) {
	if err := f.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(o.out, f.output.String())
			return false, Success
		}
		return false, o.fail(err, Invalid)
	}
	if f.NArg() != 0 {
		return false, o.fail(fmt.Errorf("unexpected positional arguments"), Invalid)
	}
	return true, Success
}
