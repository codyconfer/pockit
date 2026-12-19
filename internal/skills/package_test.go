package skills

import "testing"

func TestPackageAdapterSelection(t *testing.T) {
	plain, err := PackageAdapterFor(Options{})
	if err != nil || plain != nil {
		t.Fatalf("plain skills adapter = %v, %v", plain, err)
	}
	adapter, err := PackageAdapterFor(Options{PiExtension: true})
	if err != nil || adapter == nil || adapter.Type() != PiPackage || adapter.Host() != "Pi" {
		t.Fatalf("Pi adapter = %v, %v", adapter, err)
	}
	if adapter.SkillPath("writer/SKILL.md") != "writer/SKILL.md" {
		t.Fatal("Pi skill path changed")
	}
	if _, _, err := packageIdentity(nil, "team-docs", ""); err == nil {
		t.Fatal("plain output accepted package metadata")
	}
	if _, _, err := packageIdentity(adapter, "team-docs", "v1"); err == nil {
		t.Fatal("invalid version accepted")
	}
}
