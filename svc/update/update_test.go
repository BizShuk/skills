package update

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bizshuk/skills/svc/fetch"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mkSource writes a local marketplace source whose plugin "p" offers the
// given skills, and returns the source root.
func mkSource(t *testing.T, skills ...string) string {
	t.Helper()
	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, ".claude-plugin"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, ".claude-plugin/marketplace.json"),
		[]byte(`{"plugins": [{"name": "p", "source": "./p"}]}`), 0o644))
	for _, s := range skills {
		dir := filepath.Join(root, "p", "skills", s)
		require.NoError(t, os.MkdirAll(dir, 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# "+s), 0o644))
	}
	return root
}

func projectEntry(source, project string, skills ...string) Entry {
	return Entry{
		Source:      source,
		ProjectPath: project,
		Agents:      []string{"claude-code"},
		Scope:       ScopeProject,
		Depth:       3,
		Skills:      skills,
	}
}

func installed(project, skill string) bool {
	_, err := os.Stat(filepath.Join(project, ".claude/skills", skill, "SKILL.md"))
	return err == nil
}

// TestRun_UntracksSkillDroppedBySource: a skill the source stops offering is
// dropped from the entry but its copy stays on disk.
func TestRun_UntracksSkillDroppedBySource(t *testing.T) {
	isolateFetchTemp(t)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	project := t.TempDir()
	src := mkSource(t, "keep", "drop")
	require.NoError(t, Save(&InstallsFile{Version: 1, Entries: []Entry{projectEntry(src, project, "keep", "drop")}}))

	require.NoError(t, Run(nil))
	require.True(t, installed(project, "keep"))
	require.True(t, installed(project, "drop"))

	require.NoError(t, os.RemoveAll(filepath.Join(src, "p/skills/drop")))
	require.NoError(t, Run(nil))

	assert.True(t, installed(project, "keep"))
	assert.True(t, installed(project, "drop"), "update must only touch records, never delete from disk")
	f, err := Load()
	require.NoError(t, err)
	assert.Equal(t, []string{"keep"}, f.Entries[0].Skills)
}

// TestRun_LeavesUntrackedProjectSkills: skills in the project dir that no
// entry tracks are never touched by update.
func TestRun_LeavesUntrackedProjectSkills(t *testing.T) {
	isolateFetchTemp(t)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	project := t.TempDir()
	own := filepath.Join(project, ".claude/skills/own")
	require.NoError(t, os.MkdirAll(own, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(own, "SKILL.md"), []byte("# own"), 0o644))
	src := mkSource(t, "a")
	require.NoError(t, Save(&InstallsFile{Version: 1, Entries: []Entry{projectEntry(src, project, "a", "gone")}}))

	require.NoError(t, Run(nil))

	assert.True(t, installed(project, "own"))
	assert.True(t, installed(project, "a"))
}

// TestRun_PrintsUpdatedSkillNamesIndentedDimGrey: each skill refreshed by an
// entry is listed on its own indented line under the [OK] summary, in dim grey.
func TestRun_PrintsUpdatedSkillNamesIndentedDimGrey(t *testing.T) {
	isolateFetchTemp(t)
	lipgloss.SetColorProfile(termenv.ANSI256)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	project := t.TempDir()
	src := mkSource(t, "also", "keep")
	require.NoError(t, Save(&InstallsFile{Version: 1, Entries: []Entry{
		projectEntry(src, project, "also", "keep"),
	}}))

	out := captureStdout(t, func() {
		require.NoError(t, Run(nil))
	})

	ok := fmt.Sprintf("[OK] updated skills for %s\n", project)
	idx := strings.Index(out, ok)
	require.NotEqual(t, -1, idx, "missing OK summary in %q", out)
	rest := out[idx+len(ok):]
	want := "  \x1b[2;38;5;240malso\x1b[0m\n  \x1b[2;38;5;240mkeep\x1b[0m\n"
	assert.True(t, strings.HasPrefix(rest, want), "skill names should follow the OK line indented in dim grey, got %q", rest)
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	require.NoError(t, err)
	orig := os.Stdout
	os.Stdout = w
	var buf bytes.Buffer
	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(&buf, r)
		close(done)
	}()
	fn()
	require.NoError(t, w.Close())
	os.Stdout = orig
	<-done
	return buf.String()
}

// isolateFetchTemp keeps fetch.Cleanup away from the real temp root.
func isolateFetchTemp(t *testing.T) {
	t.Helper()
	old := fetch.TempRoot
	fetch.TempRoot = t.TempDir()
	t.Cleanup(func() { fetch.TempRoot = old })
}
