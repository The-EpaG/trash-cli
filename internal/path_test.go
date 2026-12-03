package internal

import (
	"path/filepath"
	"testing"
)

func TestHomeTrashPaths(t *testing.T) {
	t.Run("XDG_DATA_HOME set", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("XDG_DATA_HOME", dir)

		got, err := HomeTrashPaths()
		if err != nil {
			t.Fatal(err)
		}

		rootWant := filepath.Join(dir, "Trash")
		filesWant := filepath.Join(rootWant, "files")
		infoWant := filepath.Join(rootWant, "info")

		if got.Root != rootWant {
			t.Fatalf("got %q, want %q", got.Root, rootWant)
		}
		if got.Files != filesWant {
			t.Fatalf("got %q, want %q", got.Files, filesWant)
		}
		if got.Info != infoWant {
			t.Fatalf("got %q, want %q", got.Info, infoWant)
		}
	})

	t.Run("XDG_DATA_HOME not set but HOME is set", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("XDG_DATA_HOME", "")
		t.Setenv("HOME", dir)

		got, err := HomeTrashPaths()
		if err != nil {
			t.Fatal(err)
		}

		rootWant := filepath.Join(dir, ".local", "share", "Trash")
		filesWant := filepath.Join(rootWant, "files")
		infoWant := filepath.Join(rootWant, "info")

		if got.Root != rootWant {
			t.Fatalf("got %q, want %q", got.Root, rootWant)
		}
		if got.Files != filesWant {
			t.Fatalf("got %q, want %q", got.Files, filesWant)
		}
		if got.Info != infoWant {
			t.Fatalf("got %q, want %q", got.Info, infoWant)
		}
	})

	t.Run("XDG_DATA_HOME is relative", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("XDG_DATA_HOME", "./")
		t.Setenv("HOME", dir)

		got, err := HomeTrashPaths()

		if err == nil {
			t.Fatalf("got %v, want an error", got)
		}
	})

	t.Run("Neither XDG_DATA_HOME nor HOME is set", func(t *testing.T) {
		t.Setenv("XDG_DATA_HOME", "")
		t.Setenv("HOME", "")

		got, err := HomeTrashPaths()

		if err == nil {
			t.Fatalf("got %v, want an error", got)
		}
	})
}
