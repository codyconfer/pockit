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
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte("invalid"), 0600); err != nil {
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
