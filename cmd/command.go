package cmd

import (
	"github.com/codyconfer/pockit/internal/app"
	"github.com/codyconfer/pockit/internal/planning"
	"github.com/spf13/cobra"
)

type inputFlags struct {
	inputs app.Inputs
	skill  string
	cache  string
}

func (in *inputFlags) bindCobra(cmd *cobra.Command) {
	flags := cmd.Flags()
	flags.StringVar(&in.inputs.Catalog, "catalog", "", "catalog input (user config, then embedded by default)")
	flags.StringVar(&in.inputs.Catalog, "sources", "", "alias for --catalog")
	flags.StringVar(&in.inputs.Schema, "schema", "", "schema input (embedded by default)")
	flags.StringVar(&in.inputs.Inheritance, "inheritance", "", "inheritance input (user config, then embedded by default)")
	flags.StringVar(&in.inputs.Inheritance, "skills", "", "alias for --inheritance")
	flags.StringVar(&in.skill, "skill", "", "selected skill; omission selects all")
	flags.StringVar(&in.cache, "cache", "", "private cache outside project")
}

func (in inputFlags) plan() (*app.Session, planning.Report, error) {
	session, err := app.Open(in.inputs, in.cache)
	if err != nil {
		return nil, planning.Report{}, err
	}
	plan, err := session.Plan(in.skill)
	return session, plan, err
}
