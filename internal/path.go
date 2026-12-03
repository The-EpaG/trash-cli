package internal

import (
	"fmt"
	"os"
	"path/filepath"
)

type TrashPaths struct {
	Root  string
	Files string
	Info  string
}

func NewTrashPaths(dataHome string) *TrashPaths {
	root := filepath.Join(dataHome, "Trash")
	files := filepath.Join(root, "files")
	info := filepath.Join(root, "info")

	return &TrashPaths{root, files, info}
}

func HomeTrashPaths() (*TrashPaths, error) {
	dataHome := os.Getenv("XDG_DATA_HOME")

	if dataHome != "" {
		if !filepath.IsAbs(dataHome) {
			return nil, fmt.Errorf("XDG_DATA_HOME must be absolute: %q", dataHome)
		}

		return NewTrashPaths(dataHome), nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("cannot determine home directory: %w", err)
	}
	if home == "" {
		return nil, fmt.Errorf("XDG_DATA_HOME and HOME not set or missing")
	}

	return NewTrashPaths(filepath.Join(home, ".local", "share")), nil
}
