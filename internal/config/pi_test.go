package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLoadPiSettings(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if _, err := Install(false); err != nil {
		t.Fatal(err)
	}
	path, err := ConfigPath()
	if err != nil {
		t.Fatal(err)
	}
	body := []byte(`{"sources":{},"skills":{},"pi":{"extensions":["npm:sample-extension"],"skills":"/tmp/pi-skills"}}`)
	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatal(err)
	}
	got, err := LoadPi()
	if err != nil || got.Skills != "/tmp/pi-skills" || !reflect.DeepEqual(got.Extensions, []string{"npm:sample-extension"}) {
		t.Fatalf("Pi settings = %+v, %v", got, err)
	}
	if _, err := os.Stat(filepath.Dir(path)); err != nil {
		t.Fatal(err)
	}
}
