package app

import (
	"fmt"
	"os"

	"github.com/codyconfer/pockit/data"
	"github.com/codyconfer/pockit/internal/catalog"
	"github.com/codyconfer/pockit/internal/config"
	"github.com/codyconfer/pockit/internal/inheritance"
)

type Inputs struct {
	Catalog, Schema, Inheritance string
	Embedded                     bool
}
type Service struct {
	Catalog     catalog.Catalog
	Inheritance inheritance.Graph
}

func readOverride(path string, fallback []byte) ([]byte, error) {
	if path == "" {
		return fallback, nil
	}
	b, e := os.ReadFile(path)
	if e != nil {
		return nil, fmt.Errorf("read input %q: %w", path, e)
	}
	return b, nil
}
func Load(in Inputs) (*Service, error) {
	var configuredCatalog, configuredSkills []byte
	if !in.Embedded && (in.Catalog == "" || in.Inheritance == "") {
		var err error
		configuredCatalog, configuredSkills, err = config.Load()
		if err != nil {
			return nil, err
		}
	}
	if configuredCatalog == nil {
		configuredCatalog = data.Catalog
	}
	if configuredSkills == nil {
		configuredSkills = data.Skills
	}
	b, e := readOverride(in.Catalog, configuredCatalog)
	if e != nil {
		return nil, e
	}
	schema, e := readOverride(in.Schema, data.Schema)
	if e != nil {
		return nil, e
	}
	c, e := catalog.Parse(b, schema)
	if e != nil {
		return nil, e
	}
	skills, e := readOverride(in.Inheritance, configuredSkills)
	if e != nil {
		return nil, e
	}
	g, e := inheritance.Parse(skills, c)
	if e != nil {
		return nil, e
	}
	return &Service{Catalog: c, Inheritance: g}, nil
}
func (s *Service) Resolve(skill string) ([]inheritance.Resolved, error) {
	return inheritance.Resolve(s.Catalog, s.Inheritance, skill)
}
