package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSource(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"alpha", "zeta", "not-a-skill"} {
		if err := os.Mkdir(filepath.Join(root, name), 0755); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"alpha", "zeta"} {
		if err := os.WriteFile(filepath.Join(root, name, "SKILL.md"), []byte("---\nname: "+name+"\n---\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "SKILL.md"), []byte("not a child"), 0644); err != nil {
		t.Fatal(err)
	}
	source, err := (&App{}).LoadSource(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(source.Skills) != 2 || source.Skills[0].Name != "alpha" || source.Skills[1].Name != "zeta" {
		t.Fatalf("unexpected skills: %#v", source.Skills)
	}
	if _, err := (&App{}).LoadSource(filepath.Join(root, "missing")); err == nil {
		t.Fatal("expected missing source error")
	}
}

func TestLoadDestination(t *testing.T) {
	root := t.TempDir()
	destination, err := (&App{}).LoadDestination(root)
	if err != nil {
		t.Fatal(err)
	}
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	if destination.Path != resolved || destination.Name != filepath.Base(resolved) {
		t.Fatalf("unexpected destination: %#v", destination)
	}
	file := filepath.Join(root, "file")
	if err := os.WriteFile(file, []byte("data"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := (&App{}).LoadDestination(file); err == nil {
		t.Fatal("expected file to be rejected")
	}
	if _, err := (&App{}).LoadDestination(filepath.Join(root, "missing")); err == nil {
		t.Fatal("expected missing destination to be rejected")
	}
}
