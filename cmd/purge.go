package cmd

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/The-EpaG/trash-cli/internal"
	"github.com/spf13/cobra"
)

// purgeCmd represents the purge command
var PurgeCmd = &cobra.Command{
	Use:   "purge",
	Short: "Empty the trash",
	Long:  `Empty all files from the trash.`,
	Run: func(cmd *cobra.Command, args []string) {
		trashPaths, err := internal.HomeTrashPaths()
		if err != nil {
			log.Fatalf("Error purging trash: %v", err)
		}

		if err := emptyTrash(trashPaths.Files, trashPaths.Info); err != nil {
			log.Fatalf("Error purging trash: %v", err)
		}
	},
}

// emptyTrash empties the trash directories.
func emptyTrash(filesDir, infoDir string) error {
	var errs []error

	filesIsEmpty, err := clearAFolder(filesDir)
	if err != nil {
		errs = append(errs, fmt.Errorf("cannot empty trash files: %w", err))
	}

	infoIsEmpty, err := clearAFolder(infoDir)
	if err != nil {
		errs = append(errs, fmt.Errorf("cannot empty trash info: %w", err))
	}

	if filesIsEmpty && infoIsEmpty {
		log.Printf("Bin already empty.")
	}

	return errors.Join(errs...)
}

// return a bool that represent if the folder is empty
func clearAFolder(folderPath string) (bool, error) {
	dir, isEmpty, err := internal.IsFolderEmpty(folderPath)
	if err != nil {
		return false, err
	}

	if isEmpty {
		return true, nil
	}

	var errs []error
	for _, d := range dir {
		if err = os.RemoveAll(filepath.Join(folderPath, d.Name())); err != nil {
			errs = append(errs, fmt.Errorf("item %q: %w", d.Name(), err))
		}
	}

	return false, errors.Join(errs...)
}
