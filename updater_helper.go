package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"
)

func runUpdateHelper(args []string) {
	if len(args) != 6 {
		return
	}
	pid, err := strconv.Atoi(args[0])
	if err != nil {
		return
	}
	target, staged, relativeExe, stage, helperDir := args[1], args[2], args[3], args[4], args[5]
	// Preserve the backup if rollback fails.
	cleanupStage := true
	defer func() {
		if cleanupStage {
			_ = os.RemoveAll(stage)
		}
	}()
	defer os.RemoveAll(helperDir)
	if err = waitForExit(pid, 2*time.Minute); err != nil {
		writeUpdateError(err)
		return
	}
	backup := filepath.Join(stage, "previous")
	if err = os.Rename(target, backup); err != nil {
		writeUpdateError(fmt.Errorf("could not move old version: %w", err))
		restartApp(target, relativeExe)
		return
	}
	if err = os.Rename(staged, target); err != nil {
		if restoreErr := os.Rename(backup, target); restoreErr != nil {
			cleanupStage = false
			writeUpdateError(fmt.Errorf("could not install update: %v; restore the previous app from %s: %v", err, backup, restoreErr))
			return
		}
		writeUpdateError(fmt.Errorf("could not install update: %w", err))
		restartApp(target, relativeExe)
		return
	}
	if err = restartApp(target, relativeExe); err != nil {
		failed := filepath.Join(stage, "failed")
		if moveErr := os.Rename(target, failed); moveErr != nil {
			cleanupStage = false
			writeUpdateError(fmt.Errorf("could not start update: %v; previous app saved at %s: %v", err, backup, moveErr))
			return
		}
		if restoreErr := os.Rename(backup, target); restoreErr != nil {
			cleanupStage = false
			writeUpdateError(fmt.Errorf("could not start update: %v; restore previous app from %s: %v", err, backup, restoreErr))
			return
		}
		writeUpdateError(fmt.Errorf("could not start updated app; restored previous version: %w", err))
		_ = restartApp(target, relativeExe)
	}
}
func restartApp(target, relativeExe string) error {
	executable := target
	if relativeExe != "" {
		executable = filepath.Join(target, relativeExe)
	}
	cmd := exec.Command(executable)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
func writeUpdateError(err error) {
	dir, e := os.UserConfigDir()
	if e != nil {
		return
	}
	dir = filepath.Join(dir, "skill-mirror")
	if e = os.MkdirAll(dir, 0700); e != nil {
		return
	}
	_ = os.WriteFile(filepath.Join(dir, "update-error.txt"), []byte(err.Error()), 0600)
}

// TakeUpdateError consumes a message left by the update helper after a failed installation.
func (a *App) TakeUpdateError() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	path := filepath.Join(dir, "skill-mirror", "update-error.txt")
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	_ = os.Remove(path)
	return string(data)
}
