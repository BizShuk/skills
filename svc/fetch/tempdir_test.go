package fetch

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCleanup_RemovesAllFetchDirsOnly(t *testing.T) {
	tmp := t.TempDir()
	old := TempRoot
	TempRoot = tmp
	t.Cleanup(func() { TempRoot = old })

	leftover := filepath.Join(tmp, "skills-fetch-old")
	require.NoError(t, os.MkdirAll(filepath.Join(leftover, "skills", "a"), 0o755))
	current, err := newTempDir()
	require.NoError(t, err)
	assert.Equal(t, tmp, filepath.Dir(current))
	unrelated := filepath.Join(tmp, "other")
	require.NoError(t, os.Mkdir(unrelated, 0o755))

	require.NoError(t, Cleanup())
	assert.NoDirExists(t, leftover)
	assert.NoDirExists(t, current)
	assert.DirExists(t, unrelated)
}
