package internal

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Constants for better readability and maintainability, as per the Trash Specification.
const (
	TrashInfoExt        = ".trashinfo"
	DefaultPermissions  = 0700 // Owner-only rwx
	InfoFilePermissions = 0600 // Owner-only rw
	TrashInfoSection    = "[Trash Info]"
)

// TrashInfo struct to represent the data from .trashinfo files
type TrashInfo struct {
	Path         string
	DeletionDate string
	TrashFile    string
}

func IsFolderEmpty(folderPath string) ([]os.DirEntry, bool, error) {
	dir, err := os.ReadDir(folderPath)
	if err != nil {
		return nil, false, err
	}

	return dir, len(dir) == 0, nil
}

// ParseTrashInfo reads and parses a .trashinfo file.
func ParseTrashInfo(infoFilePath string) (*TrashInfo, error) {
	data, err := os.ReadFile(infoFilePath)
	if err != nil {
		return nil, fmt.Errorf("cannot read info file '%s': %w", infoFilePath, err)
	}

	info := &TrashInfo{
		TrashFile: strings.TrimSuffix(filepath.Base(infoFilePath), TrashInfoExt),
	}

	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)

		switch {
		case strings.HasPrefix(line, "Path="):
			info.Path = strings.TrimPrefix(line, "Path=")

		case strings.HasPrefix(line, "DeletionDate="):
			info.DeletionDate = strings.TrimPrefix(line, "DeletionDate=")
		}
	}

	return info, nil
}
