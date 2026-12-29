package fetch

import (
	"errors"
	"os"
	"path/filepath"
)

// TEMP_DIR_PATTERN names every tempdir this package materializes into.
const TEMP_DIR_PATTERN = "skills-fetch-*"

// TempRoot is the parent of every fetch tempdir. It is fixed rather than taken
// from $TMPDIR because /tmp is RAM-backed on some hosts; it is a var only so
// tests can point it at t.TempDir().
var TempRoot = "/var/tmp"

func newTempDir() (string, error) {
	return os.MkdirTemp(TempRoot, TEMP_DIR_PATTERN)
}

// Cleanup removes every fetch tempdir, including ones left behind by earlier
// runs. Call it once a command no longer reads any materialized source; a
// concurrent skills process would lose its downloads too.
func Cleanup() error {
	dirs, err := filepath.Glob(filepath.Join(TempRoot, TEMP_DIR_PATTERN))
	if err != nil {
		return err
	}
	var errs []error
	for _, dir := range dirs {
		errs = append(errs, os.RemoveAll(dir))
	}
	return errors.Join(errs...)
}
