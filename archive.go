package main

import (
	"fmt"

	"github.com/mholt/archiver/v3"
)

// Extract unpacks the zip archive at archivePath into outDir, dropping the archive's top-level folder
// (top/a.txt is written to outDir/a.txt).
func Extract(archivePath, outDir string) error {
	if err := (&archiver.Zip{StripComponents: 1}).Unarchive(archivePath, outDir); err != nil {
		return fmt.Errorf("unarchive %s: %w", archivePath, err)
	}
	return nil
}
