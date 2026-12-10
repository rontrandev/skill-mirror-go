package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type CopySkill struct {
	Source string `json:"source"`
	Name   string `json:"name"`
}
type CopyResult struct {
	Skill       string `json:"skill"`
	Destination string `json:"destination"`
	Status      string `json:"status"`
	Message     string `json:"message"`
}

// CopySkills copies selected skill directories without replacing existing entries.
func (a *App) CopySkills(skills []CopySkill, destinations []string) ([]CopyResult, error) {
	if len(skills) == 0 || len(destinations) == 0 {
		return nil, fmt.Errorf("select at least one skill and destination")
	}
	results := make([]CopyResult, 0, len(skills)*len(destinations))
	for _, destPath := range destinations {
		destination, destErr := a.LoadDestination(destPath)
		for _, skill := range skills {
			result := CopyResult{Skill: skill.Name, Destination: destPath}
			if destErr != nil {
				result.Status = "error"
				result.Message = destErr.Error()
			} else {
				result.Status, result.Message = copySkill(skill, destination.Path)
			}
			results = append(results, result)
		}
	}
	return results, nil
}

func copySkill(skill CopySkill, destination string) (string, string) {
	resolved, info, err := validateSkill(skill, destination)
	if err != nil {
		return "error", err.Error()
	}
	target := filepath.Join(destination, skill.Name)
	// Mkdir reserves the name without replacing a file, directory, or symlink.
	if err = os.Mkdir(target, info.Mode().Perm()); err != nil {
		if os.IsExist(err) {
			return "skipped", "A destination with this name already exists"
		}
		return "error", err.Error()
	}
	if err = copyContents(resolved, target); err != nil {
		if cleanupErr := os.RemoveAll(target); cleanupErr != nil {
			return "error", fmt.Sprintf("%v; could not remove incomplete copy: %v", err, cleanupErr)
		}
		return "error", err.Error()
	}
	return "copied", ""
}

func validateSkill(skill CopySkill, destination string) (string, os.FileInfo, error) {
	if skill.Name == "" || skill.Name == "." || skill.Name == ".." || filepath.Base(skill.Name) != skill.Name || strings.ContainsAny(skill.Name, `/\`) {
		return "", nil, fmt.Errorf("invalid skill name")
	}
	source, err := filepath.Abs(skill.Source)
	if err != nil {
		return "", nil, err
	}
	source, err = filepath.EvalSymlinks(source)
	if err != nil {
		return "", nil, fmt.Errorf("source folder unavailable: %w", err)
	}
	skillPath := filepath.Join(source, skill.Name)
	resolved, err := filepath.EvalSymlinks(skillPath)
	if err != nil {
		return "", nil, fmt.Errorf("skill unavailable: %w", err)
	}
	info, err := os.Stat(resolved)
	if err != nil || !info.IsDir() {
		return "", nil, fmt.Errorf("skill is not a directory")
	}
	marker, err := os.Stat(filepath.Join(resolved, "SKILL.md"))
	if err != nil || !marker.Mode().IsRegular() {
		return "", nil, fmt.Errorf("skill no longer contains SKILL.md")
	}
	rel, err := filepath.Rel(resolved, destination)
	if err != nil || rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))) {
		return "", nil, fmt.Errorf("destination is inside the skill folder")
	}
	return resolved, info, nil
}

func copyContents(source, target string) error {
	entries, err := os.ReadDir(source)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		from, to := filepath.Join(source, entry.Name()), filepath.Join(target, entry.Name())
		info, err := os.Lstat(from)
		if err != nil {
			return err
		}
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			link, err := os.Readlink(from)
			if err != nil {
				return err
			}
			if err = os.Symlink(link, to); err != nil {
				return err
			}
		case info.IsDir():
			if err = os.Mkdir(to, info.Mode().Perm()); err != nil {
				return err
			}
			if err = copyContents(from, to); err != nil {
				return err
			}
		case info.Mode().IsRegular():
			if err = copyFile(from, to, info.Mode().Perm()); err != nil {
				return err
			}
		default:
			return fmt.Errorf("unsupported file type: %s", from)
		}
	}
	return nil
}
func copyFile(from, to string, mode os.FileMode) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}
