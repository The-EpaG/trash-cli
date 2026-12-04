package main

import (
	"fmt"
	"log"
	"os"

	"github.com/spf13/cobra"

	"forgejo.epag-home-internal.duckdns.org/epag/Trash-Cli/cmd"
	"forgejo.epag-home-internal.duckdns.org/epag/Trash-Cli/internal"
	"forgejo.epag-home-internal.duckdns.org/epag/Trash-Cli/internal/version"
)

var rootCmd = &cobra.Command{
	Use:     "trash",
	Short:   "A command-line utility for managing the trash",
	Long:    `trash is a command-line utility that allows you to manage files and directories in the trash, based on the XDG Trash specification.`,
	Version: version.Get(),
}

// init executes at application start
func init() {
	log.SetFlags(0)

	// Register Cobra commands
	rootCmd.AddCommand(cmd.ListCmd)
	rootCmd.AddCommand(cmd.RemoveCmd)
	rootCmd.AddCommand(cmd.RestoreCmd)
	rootCmd.AddCommand(cmd.PurgeCmd)
}

func main() {
	if err := ensureDirs(); err != nil {
		log.Fatalf("Critical error: %v", err)
	}

	if err := rootCmd.Execute(); err != nil {
		log.Fatalf("Critical error: %v", err)
	}
}

func ensureDirs() error {
	trashPaths, err := internal.HomeTrashPaths()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(trashPaths.Files, internal.DefaultPermissions); err != nil {
		return fmt.Errorf("error creating files directory: %w", err)
	}

	if err := os.MkdirAll(trashPaths.Info, internal.DefaultPermissions); err != nil {
		return fmt.Errorf("error creating info directory: %w", err)
	}

	return nil
}
