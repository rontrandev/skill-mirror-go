//go:build !windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestUpdateHelperReplacesAndRestarts(t *testing.T) {
	root := t.TempDir()
	stage := filepath.Join(root, "stage")
	if err := os.Mkdir(stage, 0700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, "app")
	staged := filepath.Join(stage, "new")
	marker := filepath.Join(root, "started")
	if err := os.WriteFile(target, []byte("old version"), 0755); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\nprintf new > '" + marker + "'\n"
	if err := os.WriteFile(staged, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	proc := exec.Command("true")
	if err := proc.Start(); err != nil {
		t.Fatal(err)
	}
	pid := proc.Process.Pid
	if err := proc.Wait(); err != nil {
		t.Fatal(err)
	}
	helper := filepath.Join(root, "helper")
	if err := os.Mkdir(helper, 0700); err != nil {
		t.Fatal(err)
	}
	runUpdateHelper([]string{strconv.Itoa(pid), target, staged, "", stage, helper})
	for until := time.Now().Add(2 * time.Second); time.Now().Before(until); {
		data, err := os.ReadFile(marker)
		if err == nil && string(data) == "new" {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("updated app did not restart")
}
