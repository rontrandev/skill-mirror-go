package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMirrorSkills(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	dest := filepath.Join(root, "destination")
	existing := filepath.Join(root, "existing")
	for _, dir := range []string{filepath.Join(source, "alpha"), dest, existing, filepath.Join(existing, "alpha")} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	marker := filepath.Join(source, "alpha", "SKILL.md")
	if err := os.WriteFile(marker, []byte("original"), 0644); err != nil {
		t.Fatal(err)
	}
	a := &App{}
	skills := []CopySkill{{Source: source, Name: "alpha"}}
	results, err := a.MirrorSkills(skills, []string{dest, existing})
	if err != nil {
		t.Fatal(err)
	}
	if results[0].Status != "mirrored" || results[1].Status != "skipped" {
		t.Fatalf("unexpected results: %#v", results)
	}
	target := filepath.Join(dest, "alpha")
	if info, err := os.Lstat(target); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("not a link: %v", err)
	}
	if err := os.WriteFile(marker, []byte("updated"), 0644); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(target, "SKILL.md"))
	if err != nil || string(data) != "updated" {
		t.Fatalf("mirror did not update: %q %v", data, err)
	}
	results, err = a.MirrorSkills(skills, []string{dest})
	if err != nil || results[0].Status != "unchanged" {
		t.Fatalf("repeat: %#v %v", results, err)
	}
	if result, _ := a.MirrorSkills(skills, []string{filepath.Join(source, "alpha")}); result[0].Status != "error" {
		t.Fatal("nested destination accepted")
	}
}
