package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// MirrorSkills creates links to source skill directories, without replacing entries.
func (a *App) MirrorSkills(skills []CopySkill, destinations []string) ([]CopyResult, error) {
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
				result.Status, result.Message = mirrorSkill(skill, destination.Path)
			}
			results = append(results, result)
		}
	}
	return results, nil
}
func mirrorSkill(skill CopySkill, destination string) (string, string) {
	source, _, err := validateSkill(skill, destination)
	if err != nil {
		return "error", err.Error()
	}
	target := filepath.Join(destination, skill.Name)
	if err := os.Symlink(source, target); err != nil {
		if os.IsExist(err) {
			// Recognize an existing link to this source without replacing it.
			if existing, e := filepath.EvalSymlinks(target); e == nil && existing == source {
				if info, e := os.Lstat(target); e == nil && info.Mode()&os.ModeSymlink != 0 {
					return "unchanged", "Already mirrored to this source"
				}
			}
			return "skipped", "A destination with this name already exists"
		}
		return "error", fmt.Sprintf("could not create symbolic link: %v", err)
	}
	return "mirrored", ""
}
