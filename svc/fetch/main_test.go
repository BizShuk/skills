package fetch

import (
	"os"
	"testing"
)

// TestMain keeps every test's downloads out of the real temp root.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "fetch-test-*")
	if err != nil {
		panic(err)
	}
	TempRoot = dir
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
