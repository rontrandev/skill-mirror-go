package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCopySkills(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	dest := filepath.Join(root, "destination")
	other := filepath.Join(root, "other")
	for _, dir := range []string{filepath.Join(source, "alpha", "nested"), dest, other} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	for name, data := range map[string]string{"SKILL.md": "skill contents", "nested/script": "nested contents"} {
		if err := os.WriteFile(filepath.Join(source, "alpha", name), []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("nested/script", filepath.Join(source, "alpha", "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(other, "alpha"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, "alpha", "keep"), []byte("original"), 0644); err != nil {
		t.Fatal(err)
	}
	results, err := (&App{}).CopySkills([]CopySkill{{Source: source, Name: "alpha"}}, []string{dest, other})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 || results[0].Status != "copied" || results[1].Status != "skipped" {
		t.Fatalf("unexpected results: %#v", results)
	}
	for name, want := range map[string]string{"SKILL.md": "skill contents", "nested/script": "nested contents"} {
		data, err := os.ReadFile(filepath.Join(dest, "alpha", name))
		if err != nil || string(data) != want {
			t.Fatalf("copy %s: %q %v", name, data, err)
		}
	}
	link, err := os.Readlink(filepath.Join(dest, "alpha", "link"))
	if err != nil || link != "nested/script" {
		t.Fatalf("link: %q %v", link, err)
	}
	data, err := os.ReadFile(filepath.Join(other, "alpha", "keep"))
	if err != nil || string(data) != "original" {
		t.Fatal("existing destination changed")
	}
}
func TestCopyRejectsInvalidAndNestedDestination(t *testing.T) {
	root := t.TempDir()
	skill := filepath.Join(root, "alpha")
	if err := os.Mkdir(skill, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skill, "SKILL.md"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		skill CopySkill
		dest  string
	}{{CopySkill{Source: root, Name: "../alpha"}, root}, {CopySkill{Source: root, Name: "alpha"}, skill}} {
		status, _ := copySkill(test.skill, test.dest)
		if status != "error" {
			t.Fatalf("expected error: %#v", test)
		}
	}
}
