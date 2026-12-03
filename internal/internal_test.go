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
		defer file.Close()

		_, got, err := IsFolderEmpty(dir)
		if err != nil {
			t.Fatal(err)
		}

		if got {
			t.Fatalf("got %t, want %t", got, false)
		}
	})

	t.Run("Folder don't exist", func(t *testing.T) {
		_, got, err := IsFolderEmpty("")
		if err == nil {
			t.Fatalf("got %t, want an error", got)
		}
	})
}
