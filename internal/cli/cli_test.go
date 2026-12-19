package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestDispatchErrorsAndHelp(t *testing.T) {
	for _, test := range []struct {
		name string
		args []string
		code int
		out  string
		diag string
	}{
		{"missing subcommand", []string{"sources"}, Invalid, "", "Usage (flags follow the command):"},
		{"unknown subcommand", []string{"skills", "unknown", "--json"}, Invalid, "json", "unknown command"},
		{"flag before JSON", []string{"sources", "plan", "--out", "--json=true"}, Invalid, "json", "flag provided but not defined: -out"},
		{"fetch flag on generate", []string{"skills", "generate", "--refresh"}, Invalid, "", "flag provided but not defined: -refresh"},
		{"kinds flags", []string{"sources", "kinds", "--json=true"}, Invalid, "", "sources kinds accepts only --json"},
		{"input requires explicit files", []string{"input", "--json"}, Invalid, "json", "input requires --sources FILE and --roles FILE"},
		{"input help stays text", []string{"input", "--json", "--help"}, Success, "Usage of pockit:", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			var out, diag bytes.Buffer
			if code := Run(context.Background(), test.args, &out, &diag); code != test.code {
				t.Fatalf("exit=%d want=%d stdout=%q stderr=%q", code, test.code, &out, &diag)
			}
			if test.diag == "" && diag.Len() != 0 || !bytes.Contains(diag.Bytes(), []byte(test.diag)) {
				t.Fatalf("stderr=%q want %q", &diag, test.diag)
			}
			if test.out == "json" {
				var envelope struct {
					Version int    `json:"version"`
					OK      *bool  `json:"ok"`
					Error   string `json:"error"`
				}
				if err := json.Unmarshal(out.Bytes(), &envelope); err != nil || envelope.Version != 1 || envelope.OK == nil || *envelope.OK || envelope.Error != test.diag {
					t.Fatalf("unexpected error response: %q (decode error: %v)", &out, err)
				}
			} else if test.out == "" && out.Len() != 0 || !bytes.HasPrefix(out.Bytes(), []byte(test.out)) {
				t.Fatalf("stdout=%q want %q", &out, test.out)
			}
		})
	}
}

func TestOfflineCLI(t *testing.T) {
	var kindsOut, kindsDiag bytes.Buffer
	if code := Run(context.Background(), []string{"sources", "kinds", "--json"}, &kindsOut, &kindsDiag); code != Success {
		t.Fatalf("list kinds code=%d: %s", code, kindsDiag.String())
	}
	var kinds []string
	if err := json.Unmarshal(kindsOut.Bytes(), &kinds); err != nil || len(kinds) == 0 {
		t.Fatalf("invalid kind list %q: %v", kindsOut.String(), err)
	}
	for i := 1; i < len(kinds); i++ {
		if kinds[i-1] >= kinds[i] {
			t.Fatalf("kind list not sorted: %v", kinds)
		}
	}
	for _, args := range [][]string{{"sources", "validate", "--json"}, {"sources", "plan", "--role", "as-reviewer", "--json"}} {
		var out, diag bytes.Buffer
		if code := Run(context.Background(), args, &out, &diag); code != Success {
			t.Fatalf("code=%d: %s", code, diag.String())
		}
		if !json.Valid(out.Bytes()) || bytes.Contains(out.Bytes(), []byte{27}) || diag.Len() != 0 {
			t.Fatalf("bad machine output %s stderr %s", out.String(), diag.String())
		}
	}
	var out, diag bytes.Buffer
	if Run(context.Background(), []string{"sources", "plan", "--role", "absent"}, &out, &diag) != Invalid {
		t.Fatal("unknown role exit")
	}
	dir := t.TempDir()
	catalog := filepath.Join(dir, "catalog.json")
	schema := filepath.Join(dir, "schema.json")
	roles := filepath.Join(dir, "roles.json")
	for path, content := range map[string]string{catalog: `{"custom":{"resources":[]}}`, schema: `{"type":"object"}`, roles: `{"custom":[]}`} {
		if e := os.WriteFile(path, []byte(content), 0600); e != nil {
			t.Fatal(e)
		}
	}
	out.Reset()
	diag.Reset()
	if Run(context.Background(), []string{"sources", "validate", "--json", "--catalog", catalog, "--schema", schema, "--inheritance", roles}, &out, &diag) != Success {
		t.Fatal(diag.String())
	}
	if !bytes.Contains(out.Bytes(), []byte("custom")) {
		t.Fatal("ignored overrides")
	}
}

func TestPiExtensionCLI(t *testing.T) {
	dir := t.TempDir()
	inputs := []string{}
	for name, content := range map[string]string{"catalog": `{"custom":{"resources":[]}}`, "schema": `{"type":"object"}`, "inheritance": `{"custom":[]}`} {
		path := filepath.Join(dir, name+".json")
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		inputs = append(inputs, "--"+name, path)
	}
	for _, test := range []struct {
		name string
		dry  bool
		code int
	}{
		{"dry", true, Success}, {"write", false, Success}, {"refused", false, Refused},
	} {
		t.Run(test.name, func(t *testing.T) {
			args := append([]string{"skills", "generate", "--json", "--pi-extension", "--out", filepath.Join(dir, "bundle"), "--cache", filepath.Join(dir, "cache")}, inputs...)
			if test.dry {
				args = append(args, "--dry-run")
			}
			var out, diag bytes.Buffer
			if code := Run(context.Background(), args, &out, &diag); code != test.code {
				t.Fatalf("code %d: %s", code, diag.String())
			}
			if !json.Valid(out.Bytes()) {
				t.Fatalf("not JSON: %s", out.String())
			}
			hasInstall := bytes.Contains(out.Bytes(), []byte(`"installation"`))
			if hasInstall != (test.name == "write") {
				t.Fatalf("wrong install readiness: %s", out.String())
			}
			if test.name == "write" && !bytes.Contains(diag.Bytes(), []byte("pi install ")) {
				t.Fatalf("no printed install command: %s", diag.String())
			}
		})
	}
}

func TestHumanPiPackagePrintsInstall(t *testing.T) {
	for _, mode := range []string{"default", "plain"} {
		t.Run(mode, func(t *testing.T) {
			bundle := filepath.Join(t.TempDir(), "bundle with spaces")
			args := []string{"skills", "generate", "--pi-extension", "--out", bundle, "--cache", filepath.Join(t.TempDir(), "cache")}
			if mode == "plain" {
				args = append(args, "--plain")
			}
			for _, test := range []struct {
				name string
				dry  bool
				code int
			}{
				{"dry", true, Partial}, {"write", false, Partial}, {"refused", false, Refused},
			} {
				t.Run(test.name, func(t *testing.T) {
					runArgs := append([]string{}, args...)
					if test.dry {
						runArgs = append(runArgs, "--dry-run")
					}
					var out, diag bytes.Buffer
					code := Run(context.Background(), runArgs, &out, &diag)
					if code != test.code {
						t.Fatalf("code=%d stdout=%s stderr=%s", code, out.String(), diag.String())
					}
					want := "Install in Pi: pi install '" + bundle + "'"
					if hasInstall := bytes.Contains(diag.Bytes(), []byte(want)); hasInstall != (test.name == "write") {
						t.Fatalf("wrong install instructions: %s", diag.String())
					}
				})
			}
		})
	}
}

func TestPartialPiPackagePrintsInstall(t *testing.T) {
	var out, diag bytes.Buffer
	code := Run(context.Background(), []string{"skills", "generate", "--json", "--pi-extension", "--out", filepath.Join(t.TempDir(), "bundle"), "--cache", filepath.Join(t.TempDir(), "cache")}, &out, &diag)
	if code != Partial || !json.Valid(out.Bytes()) || !bytes.Contains(out.Bytes(), []byte(`"installation"`)) || !bytes.Contains(diag.Bytes(), []byte("pi install ")) {
		t.Fatalf("code=%d stdout=%s stderr=%s", code, out.String(), diag.String())
	}
}
