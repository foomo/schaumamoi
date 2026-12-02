package mock_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/foomo/schaumamoi/pkg/internal/mock"
	"github.com/foomo/schaumamoi/pkg/internal/mock/catalog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fragmentSuffix ends a product's prompt fragment, next to its image:
// images/<id>.prompt-fragment.md. The photos command wraps each one in its system prompt.
const fragmentSuffix = ".prompt-fragment.md"

// TestPromptFragments: every product has a prompt fragment for its photo, written by hand
// and never generated, and there is none for a product the catalog does not have.
func TestPromptFragments(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(mock.FixtureDir, catalog.ImageDir)
	want := map[string]bool{}

	for _, item := range catalog.All() {
		name := strings.TrimSuffix(filepath.Base(item.ImagePath()), ".svg")
		want[name] = true

		fragment, err := os.ReadFile(filepath.Join(dir, name+fragmentSuffix))
		require.NoError(t, err, "%s (%s) has no prompt fragment", item.ItemID, item.ItemName)
		assert.NotEmpty(t, strings.TrimSpace(string(fragment)), "%s's prompt fragment is empty", item.ItemID)
	}

	found, err := filepath.Glob(filepath.Join(dir, "*"+fragmentSuffix))
	require.NoError(t, err)

	for _, path := range found {
		name := strings.TrimSuffix(filepath.Base(path), fragmentSuffix)
		assert.True(t, want[name], "%s is the prompt fragment of no product", filepath.Base(path))
	}
}
