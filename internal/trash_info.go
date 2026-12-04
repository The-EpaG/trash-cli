package internal

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// TrashInfo struct to represent the data from .trashinfo files
type TrashInfo struct {
	Path         string
	DeletionDate string
	TrashFile    string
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
