package cli

import (
	"context"
	"io"
	"os/exec"
	"path/filepath"

	"github.com/codyconfer/pockit/internal/skills"
)

type packageOutput struct {
	skills.PackageAdapter
	install      func(context.Context, string, string, bool, *skills.Installation, io.Writer) (string, error)
	instructions func(*skills.Installation) []string
}

func newPackageOutput(adapter skills.PackageAdapter) (*packageOutput, error) {
	if adapter == nil {
		return nil, nil
	}
	return &packageOutput{
		PackageAdapter: adapter,
		install:        installPiPackage,
		instructions:   func(i *skills.Installation) []string { return []string{"Install in Pi: " + i.Command} },
	}, nil
}

func installPiPackage(ctx context.Context, out, _ string, _ bool, _ *skills.Installation, diagnostics io.Writer) (string, error) {
	absolute, err := filepath.Abs(out)
	if err != nil {
		return "", err
	}
	cmd := exec.CommandContext(ctx, "pi", "install", absolute)
	cmd.Stdout, cmd.Stderr = diagnostics, diagnostics
	if err := cmd.Run(); err != nil {
		return "", err
	}
	return "Installed in Pi.", nil
}
