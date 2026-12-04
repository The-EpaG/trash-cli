package internal

import (
	"os"
	"path/filepath"
)

func getFolderContents(folderPath string) ([]string, error) {
	folderPath, err := filepath.Abs(folderPath)
	if err != nil {
		return nil, err
	}

	dir, err := os.ReadDir(folderPath)
	if err != nil {
		return nil, err
	}

	var dirPath []string
	for _, d := range dir {
		dirPath = append(dirPath, filepath.Join(folderPath, d.Name()))
	}

	return dirPath, nil
}

func IsFolderEmpty(folderPath string) ([]string, bool, error) {
	dir, err := getFolderContents(folderPath)
	if err != nil {
		return dir, false, err
	}

	return dir, len(dir) == 0, nil
}

func GetTrashContents(trashPaths *TrashPaths) ([]string, []string, error) {
	files, err := getFolderContents(trashPaths.Files)
	if err != nil {
		return files, []string{}, err
	}

	infos, err := getFolderContents(trashPaths.Info)
	if err != nil {
		return files, infos, err
	}

	return files, infos, nil
}
