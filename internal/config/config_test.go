package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/codyconfer/pockit/data"
)

func TestInstallAndDiscovery(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	dir, err := Dir()
	if err != nil {
		t.Fatal(err)
	}
	path, err := ConfigPath()
	if err != nil || path != filepath.Join(dir, "config.json") {
		t.Fatal(path, err)
	}
	paths, err := Install(false)
	if err != nil || len(paths) != 3 || paths[0] != path || paths[1] != filepath.Join(dir, "skills.json") || paths[2] != filepath.Join(dir, "pi.json") {
		t.Fatal(paths, err)
	}
	catalog, skills, err := Load()
	if err != nil {
		t.Fatal("could not load installed defaults", err)
	}
	var gotCatalog, wantCatalog, gotSkills, wantSkills any
	if err := json.Unmarshal(catalog, &gotCatalog); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data.Catalog, &wantCatalog); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(skills, &gotSkills); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data.Skills, &wantSkills); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotCatalog, wantCatalog) || !reflect.DeepEqual(gotSkills, wantSkills) {
		t.Fatal("wrong installed defaults")
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("config file is not private: %v", err)
	}
	if _, err := Install(false); !errors.Is(err, ErrRefused) {
		t.Fatal("overwrite allowed", err)
	}
	if _, err := Install(true); err != nil {
		t.Fatal(err)
	}
	if path, err := InputPath("explicit.json", "sources.json"); err != nil || path != "explicit.json" {
		t.Fatal(path, err)
	}
}

func TestDefaultPiExtension(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if _, err := Install(false); err != nil {
		t.Fatal(err)
	}
	pi, err := LoadPi()
	if err != nil || !reflect.DeepEqual(pi.Extensions, []string{"npm:billion-context-pi"}) {
		t.Fatalf("default Pi extensions = %v, %v", pi.Extensions, err)
	}
}

func TestInstallPreflight(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	dir, _ := Dir()
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(dir, "config.json")
	if err := os.WriteFile(configPath, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(false); !errors.Is(err, ErrRefused) {
		t.Fatal(err)
	}
	if _, err := os.Stat(configPath); err != nil {
		t.Fatal("preflight damaged existing config", err)
	}
}

func TestSchemaExportSafety(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "schema.json")
	if err := ExportSchema(path, false); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, data.Schema) {
		t.Fatal("schema mismatch", err)
	}
	if err := ExportSchema(path, false); !errors.Is(err, ErrRefused) {
		t.Fatal("overwrite allowed", err)
	}
	if err := ExportSchema(path, true); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.json")
	if err := os.Symlink(path, link); err != nil {
		t.Skip(err)
	}
	if err := ExportSchema(link, true); !errors.Is(err, ErrRefused) {
		t.Fatal("symlink allowed", err)
	}
	parent := filepath.Join(dir, "linked-dir")
	if err := os.Symlink(filepath.Dir(path), parent); err != nil {
		t.Fatal(err)
	}
	if err := ExportSchema(filepath.Join(parent, "other.json"), false); !errors.Is(err, ErrRefused) {
		t.Fatal("symlink directory allowed", err)
	}
	if err := ExportSchema(filepath.Dir(path), true); !errors.Is(err, ErrRefused) {
		t.Fatal("directory replacement allowed", err)
	}
}
