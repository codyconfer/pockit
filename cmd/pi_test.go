package cmd

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/codyconfer/pockit/internal/config"
)

func TestPiResetPlanAndApply(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake npm/pi commands use a POSIX shell")
	}
	home := t.TempDir()
	configHome := filepath.Join(home, "config")
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", configHome)
	piHome := filepath.Join(home, ".pi")
	if err := os.Mkdir(piHome, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(piHome, "settings.json"), []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := config.Install(false); err != nil {
		t.Fatal(err)
	}
	configPath, _ := config.ConfigPath()
	body := `{"sources":{},"roles":{},"pi":{"extensions":["npm:configured-extension"],"skills":"/tmp/skills-bundle"}}`
	if err := os.WriteFile(configPath, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	planPath := filepath.Join(home, "reset-plan.json")
	var out, diag bytes.Buffer
	if code := Run(context.Background(), []string{"pi", "reset-plan", "--out", planPath, "--extension", "npm:override", "--extension", "npm:second"}, &out, &diag); code != Success {
		t.Fatalf("plan code=%d: %s", code, diag.String())
	}
	plan, err := os.ReadFile(planPath)
	if err != nil || !strings.Contains(string(plan), "npm:override") || strings.Contains(string(plan), "npm:configured-extension") || !strings.Contains(string(plan), "/tmp/skills-bundle") {
		t.Fatalf("bad plan %s: %v", plan, err)
	}
	// Change after planning: refusal must preserve the changed data.
	if err := os.WriteFile(filepath.Join(piHome, "settings.json"), []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	diag.Reset()
	if code := RunWithInput(context.Background(), []string{"pi", "reset-apply", "--plan", planPath}, strings.NewReader("no\n"), &out, &diag); code != Refused {
		t.Fatalf("unconfirmed apply code=%d: %s", code, diag.String())
	}
	if got, err := os.ReadFile(filepath.Join(piHome, "settings.json")); err != nil || string(got) != "changed" {
		t.Fatalf("unconfirmed reset damaged Pi home: %q %v", got, err)
	}
	bin := filepath.Join(home, "bin")
	if err := os.Mkdir(bin, 0700); err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(home, "calls")
	for _, name := range []string{"npm", "pi"} {
		script := "#!/bin/sh\nprintf '%s\\n' \"$0 $*\" >> \"" + logPath + "\"\n"
		if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)
	out.Reset()
	diag.Reset()
	if code := RunWithInput(context.Background(), []string{"pi", "reset-apply", "--plan", planPath}, strings.NewReader("RESET\n"), &out, &diag); code != Success {
		t.Fatalf("confirmed apply code=%d stdout=%s stderr=%s", code, out.String(), diag.String())
	}
	if _, err := os.Lstat(piHome); !os.IsNotExist(err) {
		t.Fatalf("Pi home was not removed: %v", err)
	}
	calls, err := os.ReadFile(logPath)
	if err != nil || !strings.Contains(string(calls), "npm install --global --ignore-scripts @earendil-works/pi-coding-agent@latest") || !strings.Contains(string(calls), "pi install npm:override") || !strings.Contains(string(calls), "pi install npm:second") || !strings.Contains(string(calls), "pi install /tmp/skills-bundle") {
		t.Fatalf("wrong install sequence %q: %v", calls, err)
	}
}
