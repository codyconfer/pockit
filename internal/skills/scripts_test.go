package skills

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codyconfer/pockit/internal/cache"
	"github.com/codyconfer/pockit/internal/inheritance"
	"github.com/codyconfer/pockit/internal/planning"
)

func TestScriptsPackagedForEverySkill(t *testing.T) {
	store, err := cache.New(filepath.Join(t.TempDir(), "cache"))
	if err != nil {
		t.Fatal(err)
	}
	raw := "https://github.com/example/repo/blob/main/generate.sh"
	id := planning.ID(raw)
	body := []byte("#!/bin/sh\nprintf 'agent tool\\n'\n")
	if err := store.Write(id, cache.Record{URL: raw, Outcome: "success", MIME: "text/plain"}, body); err != nil {
		t.Fatal(err)
	}
	skills := []string{"base", "child"}
	e := planning.Entry{ID: id, URL: raw, Fetchable: true}
	for _, skill := range skills {
		e.Mappings = append(e.Mappings, planning.Mapping{Action: planning.Script, Context: inheritance.Context{Skill: skill}, Output: skill + "/" + planning.ScriptPath(id, raw)})
	}
	plan := planning.Report{Entries: []planning.Entry{e}}
	report, err := Build(context.Background(), plan, store, skills, Options{})
	if err != nil || report.Failed != 0 {
		t.Fatalf("%+v %v", report, err)
	}
	for _, skill := range skills {
		script, linked := false, false
		for _, a := range report.Artifacts {
			if a.Path == skill+"/scripts/"+id+".sh" {
				script = bytes.Equal(a.data, body)
			}
			if a.Path == skill+"/SKILL.md" {
				linked = strings.Contains(string(a.data), "(scripts/"+id+".sh)")
			}
		}
		if !script || !linked {
			t.Fatalf("script missing or unlinked in %s", skill)
		}
		prerequisites := false
		for _, a := range report.Artifacts {
			if a.Path == skill+"/scripts/README.md" {
				prerequisites = strings.Contains(string(a.data), "changing the working directory alone") &&
					strings.Contains(string(a.data), "explicit operational") &&
					strings.Contains(string(a.data), "../bundle-index.json")
			}
		}
		if !prerequisites {
			t.Fatalf("script prerequisites missing in %s", skill)
		}
	}
	if err := store.Write(id, cache.Record{URL: raw, Outcome: "failure"}, nil); err != nil {
		t.Fatal(err)
	}
	report, err = Build(context.Background(), plan, store, skills, Options{})
	if err != nil || report.Failed != 2 {
		t.Fatalf("missing cache: %+v %v", report, err)
	}
	for _, a := range report.Artifacts {
		if strings.Contains(a.Path, "/scripts/") {
			t.Fatal("packaged unavailable script")
		}
	}
}
