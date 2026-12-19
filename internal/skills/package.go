package skills

import "fmt"

// PackageType identifies the Pi package output.
type PackageType string

const PiPackage PackageType = "pi-package"

// PackageAdapter adapts Pi's layout, metadata and installation description to
// the shared skill builder. Installation side effects belong to the CLI.
type PackageAdapter interface {
	Type() PackageType
	Host() string
	ValidateName(string) error
	SkillPath(string) string
	Artifacts(skills []string, name, version string) []Artifact
	Installation(out, name string) (*Installation, error)
}

type packageAdapter struct{}

func (packageAdapter) Type() PackageType              { return PiPackage }
func (packageAdapter) Host() string                   { return "Pi" }
func (packageAdapter) ValidateName(name string) error { return ValidatePackageName(name) }
func (packageAdapter) SkillPath(path string) string   { return path }
func (packageAdapter) Artifacts(skills []string, name, version string) []Artifact {
	return piArtifacts(skills, name, version)
}
func (packageAdapter) Installation(out, _ string) (*Installation, error) {
	return piInstallation(out)
}

var piAdapter PackageAdapter = packageAdapter{}

// PackageAdapterFor resolves Pi output; a nil adapter means plain skills.
func PackageAdapterFor(opts Options) (PackageAdapter, error) {
	if opts.PiExtension {
		return piAdapter, nil
	}
	return nil, nil
}

func packageIdentity(adapter PackageAdapter, name, version string) (string, string, error) {
	if adapter == nil {
		if name != "" {
			return "", "", fmt.Errorf("package name requires Pi extension output")
		}
		if version != "" {
			return "", "", fmt.Errorf("package version requires Pi extension output")
		}
		return "", "", nil
	}
	if name == "" {
		name = DefaultPackageName
	}
	if err := ValidatePackageName(name); err != nil {
		return "", "", err
	}
	if err := adapter.ValidateName(name); err != nil {
		return "", "", err
	}
	if version == "" {
		version = DefaultPackageVersion
	}
	if err := ValidatePackageVersion(version); err != nil {
		return "", "", err
	}
	return name, version, nil
}
