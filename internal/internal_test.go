package internal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsFolderEmpty(t *testing.T) {
	t.Run("Empty folder", func(t *testing.T) {
		dir := t.TempDir()

		_, got, err := IsFolderEmpty(dir)
		if err != nil {
			t.Fatal(err)
		}

		if !got {
			t.Fatalf("got %t, want %t", got, true)
		}
	})

	t.Run("Folder not empty", func(t *testing.T) {
		dir := t.TempDir()
		file, err := os.Create(filepath.Join(dir, "example.txt"))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = file.Close() }()

		_, got, err := IsFolderEmpty(dir)
		if err != nil {
			t.Fatal(err)
		}

		if got {
			t.Fatalf("got %t, want %t", got, false)
		}
	})

	t.Run("Folder don't exist", func(t *testing.T) {
		_, got, err := IsFolderEmpty("/absurd_path")
		if err == nil {
			t.Fatalf("got %t, want an error", got)
		}
	})
}

func initGetTrashContents(t *testing.T) *TrashPaths {
	dir := t.TempDir()
	trashPaths := NewTrashPaths(dir)

	if err := os.Mkdir(trashPaths.Root, DefaultPermissions); err != nil {
		t.Fatal("cannot create a folder during the initFolder")
	}
	if err := os.Mkdir(trashPaths.Files, DefaultPermissions); err != nil {
		t.Fatal("cannot create a folder during the initFolder")
	}
	if err := os.Mkdir(trashPaths.Info, DefaultPermissions); err != nil {
		t.Fatal("cannot create a folder during the initFolder")
	}

	return trashPaths
}

func createAFile(path string) error {
	file, err := os.Create(filepath.Join(path, "example.txt"))
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()

	return nil
}

func TestGetTrashContents(t *testing.T) {
	t.Run("Empty folders", func(t *testing.T) {
		trashPaths := initGetTrashContents(t)

		files, infos, err := GetTrashContents(trashPaths)
		if err != nil {
			t.Fatalf("got %v", err)
		}

		var length = len(files) + len(infos)
		if length > 0 {
			t.Fatalf("got %v, expected %v", length, 0)
		}
	})

	t.Run("Files not empty", func(t *testing.T) {
		trashPaths := initGetTrashContents(t)

		if err := createAFile(trashPaths.Files); err != nil {
			t.Fatal(err)
		}

		files, infos, err := GetTrashContents(trashPaths)
		if err != nil {
			t.Fatalf("got %v", err)
		}

		var length = len(files) + len(infos)
		if length != 1 || len(files) != 1 {
			t.Fatalf("got %v, expected %v", length, 1)
		}
	})

	t.Run("Info not empty", func(t *testing.T) {
		trashPaths := initGetTrashContents(t)

		if err := createAFile(trashPaths.Info); err != nil {
			t.Fatal(err)
		}

		files, infos, err := GetTrashContents(trashPaths)
		if err != nil {
			t.Fatalf("got %v", err)
		}

		var length = len(files) + len(infos)
		if length != 1 || len(infos) != 1 {
			t.Fatalf("got %v, expected %v", length, 1)
		}
	})

	t.Run("Both full", func(t *testing.T) {
		trashPaths := initGetTrashContents(t)

		if err := createAFile(trashPaths.Files); err != nil {
			t.Fatal(err)
		}
		if err := createAFile(trashPaths.Info); err != nil {
			t.Fatal(err)
		}

		files, infos, err := GetTrashContents(trashPaths)
		if err != nil {
			t.Fatalf("got %v", err)
		}

		var length = len(files) + len(infos)
		if length != 2 || len(files) != 1 {
			t.Fatalf("got %v, expected %v", length, 1)
		}
	})
}
