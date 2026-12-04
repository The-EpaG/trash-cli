package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"forgejo.epag-home-internal.duckdns.org/epag/Trash-Cli/internal"
)

func TestPurgeCommand(t *testing.T) {
	t.Run("files/ and info/ not empty", func(t *testing.T) {
		trashPaths := initFolder(t)

		if err := createAFile(trashPaths.Files); err != nil {
			t.Fatal("cannot create a file")
		}
		if err := createAFile(trashPaths.Info); err != nil {
			t.Fatal("cannot create a file")
		}

		err := emptyTrash(trashPaths.Files, trashPaths.Info)
		if err != nil {
			t.Fatalf("got %v, want nil", err)
		}

		requireEmptyDir(t, trashPaths)
	})

	t.Run("info/ not empty", func(t *testing.T) {
		trashPaths := initFolder(t)

		if err := createAFile(trashPaths.Info); err != nil {
			t.Fatal("cannot create a file")
		}

		err := emptyTrash(trashPaths.Files, trashPaths.Info)
		if err != nil {
			t.Fatalf("got %v, want nil", err)
		}

		requireEmptyDir(t, trashPaths)
	})

	t.Run("Both empty", func(t *testing.T) {
		trashPaths := initFolder(t)

		err := emptyTrash(trashPaths.Files, trashPaths.Info)
		if err != nil {
			t.Fatalf("got %v, want nil", err)
		}

		requireEmptyDir(t, trashPaths)
	})

	t.Run("Missing directories return an error", func(t *testing.T) {
		dir := t.TempDir()
		trashPaths := internal.NewTrashPaths(dir)

		err := emptyTrash(trashPaths.Files, trashPaths.Info)
		if err == nil {
			t.Fatalf("expected an error, got nil")
		}
	})
}

func initFolder(t *testing.T) *internal.TrashPaths {
	dir := t.TempDir()
	trashPaths := internal.NewTrashPaths(dir)

	if err := os.Mkdir(trashPaths.Root, internal.DefaultPermissions); err != nil {
		t.Fatal("cannot create a folder during the initFolder")
	}
	if err := os.Mkdir(trashPaths.Files, internal.DefaultPermissions); err != nil {
		t.Fatal("cannot create a folder during the initFolder")
	}
	if err := os.Mkdir(trashPaths.Info, internal.DefaultPermissions); err != nil {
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

func requireEmptyDir(t *testing.T, trashPaths *internal.TrashPaths) {
	if _, err := os.Stat(trashPaths.Files); os.IsNotExist(err) {
		t.Fatalf("%s does not exist ", trashPaths.Files)
	}
	if _, err := os.Stat(trashPaths.Info); os.IsNotExist(err) {
		t.Fatalf("%s does not exist ", trashPaths.Info)
	}

	if _, isEmpty, err := internal.IsFolderEmpty(trashPaths.Files); err != nil || !isEmpty {
		t.Fatalf("got an error %v or empty folder %s", err, trashPaths.Files)
	}
	if _, isEmpty, err := internal.IsFolderEmpty(trashPaths.Info); err != nil || !isEmpty {
		t.Fatalf("got an error %v or empty folder %s", err, trashPaths.Info)
	}
}
