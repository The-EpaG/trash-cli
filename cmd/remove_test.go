package cmd

import (
	"path/filepath"
	"testing"
)

func TestNextTrashName(t *testing.T) {
	var fileName = "example.txt"
	var filePath = "/tmp/"
	var fileAbs = filepath.Join(filePath, fileName)

	t.Run("No collision", func(t *testing.T) {
		var trashFileContents []string
		var trashInfoContents []string

		fileNameCandidate := nextTrashName(fileAbs, trashFileContents, trashInfoContents)

		if fileNameCandidate != fileName {
			t.Fatalf("got %s, want %s", fileNameCandidate, fileName)
		}

	})

	t.Run("/tmp/example.txt already exist", func(t *testing.T) {
		trashFileContents := []string{"/tmp/example.txt"}
		trashInfoContents := []string{}

		fileNameCandidate := nextTrashName(fileAbs, trashFileContents, trashInfoContents)

		wanted := fileName + ".2"
		if fileNameCandidate != wanted {
			t.Fatalf("got %s, want %s", fileNameCandidate, wanted)
		}
	})

	t.Run("/tmp/example.txt.trashinfo already exist", func(t *testing.T) {
		trashFileContents := []string{}
		trashInfoContents := []string{"/tmp/example.txt.trashinfo"}

		fileNameCandidate := nextTrashName(fileAbs, trashFileContents, trashInfoContents)

		wanted := fileName + ".2"
		if fileNameCandidate != wanted {
			t.Fatalf("got %s, want %s", fileNameCandidate, wanted)
		}
	})

	t.Run("/tmp/example.txt and /tmp/example.txt.2 already exist", func(t *testing.T) {
		trashFileContents := []string{"/tmp/example.txt", "/tmp/example.txt.2"}
		trashInfoContents := []string{}

		fileNameCandidate := nextTrashName(fileAbs, trashFileContents, trashInfoContents)

		wanted := fileName + ".3"
		if fileNameCandidate != wanted {
			t.Fatalf("got %s, want %s", fileNameCandidate, wanted)
		}
	})

	t.Run("/tmp/example.txt and /tmp/example.txt.trashinfo already exist", func(t *testing.T) {
		trashFileContents := []string{"/tmp/example.txt"}
		trashInfoContents := []string{"/tmp/example.txt.trashinfo"}

		fileNameCandidate := nextTrashName(fileAbs, trashFileContents, trashInfoContents)

		wanted := fileName + ".2"
		if fileNameCandidate != wanted {
			t.Fatalf("got %s, want %s", fileNameCandidate, wanted)
		}
	})

	t.Run("/tmp/example.txt.2 already exist", func(t *testing.T) {
		trashFileContents := []string{"/tmp/example.txt.2"}
		trashInfoContents := []string{}

		fileNameCandidate := nextTrashName(fileAbs, trashFileContents, trashInfoContents)

		if fileNameCandidate != fileName {
			t.Fatalf("got %s, want %s", fileNameCandidate, fileName)
		}
	})

	t.Run("/tmp/example.txt.2 already exist and file has same name", func(t *testing.T) {
		trashFileContents := []string{"/tmp/example.txt.2"}
		trashInfoContents := []string{}

		fileNameCandidate := nextTrashName("/tmp/example.txt.2", trashFileContents, trashInfoContents)

		if fileNameCandidate != "example.txt.2.2" {
			t.Fatalf("got %s, want %s", fileNameCandidate, "example.txt.2.2")
		}
	})

	t.Run("/tmp/example.txt and /tmp/example.txt.3 already exist", func(t *testing.T) {
		trashFileContents := []string{"/tmp/example.txt", "/tmp/example.txt.3"}
		trashInfoContents := []string{}

		fileNameCandidate := nextTrashName(fileAbs, trashFileContents, trashInfoContents)

		if fileNameCandidate != "example.txt.2" {
			t.Fatalf("got %s, want %s", fileNameCandidate, "example.txt.2")
		}
	})
}
