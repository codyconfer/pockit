package pi

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestSnapshotTracksTreeContentAndModes(t *testing.T) {
	root := filepath.Join(t.TempDir(), ".pi")
	before, err := Snapshot(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	afterCreate, err := Snapshot(root)
	if err != nil || before == afterCreate {
		t.Fatalf("directory creation not detected: %v %v", before, err)
	}
	file := filepath.Join(root, "settings.json")
	if err := os.WriteFile(file, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	first, err := Snapshot(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("{\"x\":1}"), 0600); err != nil {
		t.Fatal(err)
	}
	second, err := Snapshot(root)
	if err != nil || first == second {
		t.Fatalf("content change not detected: %v %v", first, err)
	}
	if err := os.Symlink("settings.json", filepath.Join(root, "link")); err != nil {
		t.Skip(err)
	}
	withLink, err := Snapshot(root)
	if err != nil || withLink == second {
		t.Fatalf("symlink not included: %v %v", withLink, err)
	}
}

func TestSnapshotRejectsRootSymlink(t *testing.T) {
	base := t.TempDir()
	real := filepath.Join(base, "real")
	if err := os.Mkdir(real, 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(base, ".pi")
	if err := os.Symlink(real, link); err != nil {
		t.Skip(err)
	}
	if _, err := Snapshot(link); err == nil {
		t.Fatal("accepted a symlink Pi home")
	}
}

func TestConfirmChanged(t *testing.T) {
	var out bytes.Buffer
	ok, err := ConfirmChanged(bytes.NewBufferString("RESET\n"), &out, "old", "new")
	if err != nil || !ok || !bytes.Contains(out.Bytes(), []byte("Pi home changed")) {
		t.Fatalf("confirmation = %v, %v, %q", ok, err, out.String())
	}
	ok, err = ConfirmChanged(bytes.NewBufferString("no\n"), &out, "old", "new")
	if err != nil || ok {
		t.Fatalf("rejection = %v, %v", ok, err)
	}
	ok, err = ConfirmChanged(bytes.NewBuffer(nil), &out, "same", "same")
	if err != nil || !ok {
		t.Fatalf("unchanged plan = %v, %v", ok, err)
	}
}
