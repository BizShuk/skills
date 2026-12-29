package fetch

import (
	"errors"
	"os"
	"path/filepath"
)

// TEMP_DIR_PATTERN names every tempdir this package materializes into.
const TEMP_DIR_PATTERN = "skills-fetch-*"

func newTempDir() (string, error) {
	return os.MkdirTemp("", TEMP_DIR_PATTERN)
}

// Cleanup removes every fetch tempdir, including ones left behind by earlier
// runs. Call it once a command no longer reads any materialized source; a
// concurrent skills process would lose its downloads too.
func Cleanup() error {
	dirs, err := filepath.Glob(filepath.Join(os.TempDir(), TEMP_DIR_PATTERN))
	if err != nil {
		return err
	}
	var errs []error
	for _, dir := range dirs {
		errs = append(errs, os.RemoveAll(dir))
	}
	return errors.Join(errs...)
}
