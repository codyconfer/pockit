package cmd

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/codyconfer/pockit/internal/skills"
)

func TestDefaultStandaloneBundleDir(t *testing.T) {
	got, err := defaultBundleDir(nil)
	if err != nil {
		t.Fatal(err)
	}
	want, err := filepath.Abs("skills")
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("default bundle dir = %q, want %q", got, want)
	}
}

func TestPackageOutputPi(t *testing.T) {
	adapter, err := skills.PackageAdapterFor(skills.Options{PiExtension: true})
	if err != nil {
		t.Fatal(err)
	}
	output, err := newPackageOutput(adapter)
	if err != nil || output == nil {
		t.Fatalf("Pi output missing: %v", err)
	}
	installation := &skills.Installation{Command: "pi install '/bundle'"}
	if output.Host() != "Pi" || output.install == nil || !reflect.DeepEqual(output.instructions(installation), []string{"Install in Pi: " + installation.Command}) {
		t.Fatalf("wrong Pi output: %+v", output)
	}
	if plain, err := newPackageOutput(nil); plain != nil || err != nil {
		t.Fatalf("plain skills have installer: %v %v", plain, err)
	}
}
