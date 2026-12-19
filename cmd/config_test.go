package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/codyconfer/pockit/data"
	"github.com/codyconfer/pockit/internal/config"
)

func TestSourcesEditorCreatesSeparateFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	marker := filepath.Join(dir, "editor-called")
	script := filepath.Join(dir, "editor")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf called > \"$EDITOR_MARKER\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("EDITOR", script)
	t.Setenv("EDITOR_MARKER", marker)
	var out, diag bytes.Buffer
	if code := Run(context.Background(), []string{"sources"}, &out, &diag); code != Success {
		t.Fatalf("sources editor: %d %s", code, &diag)
	}
	path, _ := config.SourcesPath()
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, data.Catalog) {
		t.Fatalf("sources defaults: %v", err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("editor did not run: %v", err)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(path), "config.json")); !os.IsNotExist(err) {
		t.Fatalf("sources command created config.json: %v", err)
	}
}

func TestConfigPiEditorCreatesSeparateFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	marker := filepath.Join(dir, "editor-called")
	script := filepath.Join(dir, "editor")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf called > \"$EDITOR_MARKER\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("EDITOR", script)
	t.Setenv("EDITOR_MARKER", marker)
	var out, diag bytes.Buffer
	if code := Run(context.Background(), []string{"config", "pi"}, &out, &diag); code != Success {
		t.Fatalf("config pi editor: %d %s", code, &diag)
	}
	path, _ := config.PiPath()
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("pi.json missing: %v", err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("editor did not run: %v", err)
	}
}

func TestSkillsCRUDCommands(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	run := func(args ...string) int {
		var out, diag bytes.Buffer
		return Run(context.Background(), args, &out, &diag)
	}
	if run("skills", "add", "test-skill", "--parents", "as-reviewer") != Success {
		t.Fatal("add skill failed")
	}
	if run("skills", "update", "test-skill", "--parents", "as-reviewer,as-grafana-engineer") != Success {
		t.Fatal("update skill failed")
	}
	if run("skills", "get", "test-skill") != Success {
		t.Fatal("get skill failed")
	}
	if run("skills", "delete", "test-skill") != Success {
		t.Fatal("delete skill failed")
	}
	if run("skills", "get", "test-skill") != Invalid {
		t.Fatal("deleted skill still exists")
	}
}

func TestConfigCommands(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	run := func(args []string, want int) []byte {
		t.Helper()
		var out, diag bytes.Buffer
		if code := Run(context.Background(), args, &out, &diag); code != want {
			t.Fatalf("%v: code=%d stdout=%s stderr=%s", args, code, &out, &diag)
		}
		return out.Bytes()
	}
	if got := run([]string{"config", "schema"}, Success); !bytes.Equal(got, data.Schema) {
		t.Fatal("stdout schema differs from bundled schema")
	}
	path := filepath.Join(t.TempDir(), "schema.json")
	run([]string{"config", "schema", "--out", path}, Success)
	run([]string{"config", "schema", "--out", path}, Refused)
	run([]string{"config", "schema", "--out", path, "--overwrite"}, Success)
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, data.Schema) {
		t.Fatal("file schema differs", err)
	}
	if !json.Valid(run([]string{"config", "init", "--json"}, Success)) {
		t.Fatal("invalid init report")
	}
	dir, _ := config.Dir()
	if _, err := os.Stat(filepath.Join(dir, "config.json")); err != nil {
		t.Fatal("unified config not installed", err)
	}
	run([]string{"config", "--clear"}, Success)
	run([]string{"config", "init"}, Refused)
	run([]string{"config", "init", "--overwrite"}, Success)
	if err := os.WriteFile(filepath.Join(dir, "skills.json"), []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	run([]string{"sources", "validate", "--json"}, Invalid)
	run([]string{"config", "schema"}, Success)
	run([]string{"config", "init", "--overwrite"}, Success)
	run([]string{"sources", "validate", "--json"}, Success)
	t.Setenv("EDITOR", "")
	for _, args := range [][]string{
		{"config"}, {"config", "absent"}, {"config", "init", "--out", path},
		{"config", "schema", "extra"}, {"config", "schema", "--absent"},
		{"config", "--clear", "init"}, {"config", "schema", "--clear"},
	} {
		run(args, Invalid)
	}
	for _, command := range []string{"init", "schema"} {
		run([]string{"config", command, "--help"}, Success)
	}
	var diag bytes.Buffer
	if code := Run(context.Background(), []string{"config", "schema"}, failWriter{}, &diag); code != Partial {
		t.Fatalf("failed schema output: %d", code)
	}
}
