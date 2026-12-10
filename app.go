package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct{ ctx context.Context }
type Skill struct {
	Name string `json:"name"`
	Path string `json:"path"`
}
type Source struct {
	Name   string  `json:"name"`
	Path   string  `json:"path"`
	Skills []Skill `json:"skills"`
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	setApplicationIcon()
}

// ChooseSource returns nil when the folder picker is cancelled.
func (a *App) ChooseSource() (*Source, error) {
	path, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "Choose a skills source folder"})
	if err != nil {
		return nil, fmt.Errorf("choose source folder: %w", err)
	}
	if path == "" {
		return nil, nil
	}
	return a.LoadSource(path)
}

// LoadSource finds immediate child folders containing a SKILL.md file.
func (a *App) LoadSource(path string) (*Source, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve folder: %w", err)
	}
	abs, err = filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, fmt.Errorf("open source folder: %w", err)
	}
	entries, err := os.ReadDir(abs)
	if err != nil {
		return nil, fmt.Errorf("read source folder: %w", err)
	}
	source := &Source{Name: filepath.Base(abs), Path: abs, Skills: []Skill{}}
	for _, entry := range entries {
		child := filepath.Join(abs, entry.Name())
		info, err := os.Stat(child)
		if err != nil || !info.IsDir() {
			continue
		}
		info, err = os.Stat(filepath.Join(child, "SKILL.md"))
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		source.Skills = append(source.Skills, Skill{Name: entry.Name(), Path: child})
	}
	sort.Slice(source.Skills, func(i, j int) bool { return source.Skills[i].Name < source.Skills[j].Name })
	return source, nil
}

type Destination struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// ChooseDestination returns nil when the folder picker is cancelled.
func (a *App) ChooseDestination() (*Destination, error) {
	path, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "Choose a destination folder"})
	if err != nil {
		return nil, fmt.Errorf("choose destination folder: %w", err)
	}
	if path == "" {
		return nil, nil
	}
	return a.LoadDestination(path)
}

// LoadDestination resolves and verifies a destination without changing its contents.
func (a *App) LoadDestination(path string) (*Destination, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve folder: %w", err)
	}
	abs, err = filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, fmt.Errorf("open destination folder: %w", err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil, fmt.Errorf("open destination folder: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("destination is not a folder: %s", abs)
	}
	return &Destination{Name: filepath.Base(abs), Path: abs}, nil
}
