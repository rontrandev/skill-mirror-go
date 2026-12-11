package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func makeZip(t *testing.T, name string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "update.zip")
	file, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(file)
	w, err := z.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write([]byte("content"))
	if err = z.Close(); err != nil {
		t.Fatal(err)
	}
	if err = file.Close(); err != nil {
		t.Fatal(err)
	}
	return p
}
func TestExtractZip(t *testing.T) {
	stage := t.TempDir()
	if err := extractZip(makeZip(t, "skill-mirror.app/Contents/MacOS/skill-mirror"), stage, true); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(stage, "skill-mirror.app", "Contents", "MacOS", "skill-mirror"))
	if err != nil || string(data) != "content" {
		t.Fatalf("missing executable: %v", err)
	}
	if err := extractZip(makeZip(t, "skill-mirror.app/../escape"), t.TempDir(), true); err == nil {
		t.Fatal("accepted path outside app bundle")
	}
	if err := extractZip(makeZip(t, "../../escape"), t.TempDir(), false); err == nil {
		t.Fatal("accepted traversal")
	}
}
func TestExtractLinux(t *testing.T) {
	path := filepath.Join(t.TempDir(), "release.tar.gz")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	if err = tw.WriteHeader(&tar.Header{Name: "skill-mirror", Mode: 0755, Size: 3}); err != nil {
		t.Fatal(err)
	}
	_, _ = tw.Write([]byte("app"))
	if err = tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err = gz.Close(); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "app")
	if err = extractLinux(path, target); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(target)
	if err != nil || string(data) != "app" {
		t.Fatalf("unexpected content: %v", err)
	}
}
