package mock_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/foomo/schaumamoi/pkg/internal/mock"
	"github.com/foomo/schaumamoi/pkg/internal/mock/catalog"
	"github.com/foomo/schaumamoi/pkg/internal/mock/persona"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fragmentSuffix ends a product's prompt fragment, next to its image:
// images/<id>.prompt-fragment.md. The photos command wraps each one in its system prompt.
const fragmentSuffix = ".prompt-fragment.md"

// TestPromptFragments: every product and every persona has a prompt fragment for its photo,
// written by hand and never generated, and there is none for anything else.
func TestPromptFragments(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(mock.FixtureDir, catalog.ImageDir)
	want := map[string]bool{}

	var images []string
	for _, item := range catalog.All() {
		images = append(images, item.ImagePath())
	}

	for _, p := range persona.All() {
		images = append(images, p.ImagePath())
	}

	for _, image := range images {
		name := strings.TrimSuffix(filepath.Base(image), filepath.Ext(image))
		want[name] = true

		fragment, err := os.ReadFile(filepath.Join(dir, name+fragmentSuffix))
		require.NoError(t, err, "%s has no prompt fragment", name)
		assert.NotEmpty(t, strings.TrimSpace(string(fragment)), "%s's prompt fragment is empty", name)
	}

	found, err := filepath.Glob(filepath.Join(dir, "*"+fragmentSuffix))
	require.NoError(t, err)

	for _, path := range found {
		name := strings.TrimSuffix(filepath.Base(path), fragmentSuffix)
		assert.True(t, want[name], "%s is the prompt fragment of no product or persona", filepath.Base(path))
	}
}

// TestPhotos: every product and every persona has its photo, a JPEG, where ImagePath says.
// The docs show nothing else.
func TestPhotos(t *testing.T) {
	t.Parallel()

	var paths []string
	for _, item := range catalog.All() {
		paths = append(paths, item.ImagePath())
	}

	for _, p := range persona.All() {
		paths = append(paths, p.ImagePath())
	}

	for _, path := range paths {
		photo, err := mock.Photo(path)
		require.NoError(t, err, "%s is missing: run mise run photos", path)
		assert.True(t, len(photo) > 3 && photo[0] == 0xff && photo[1] == 0xd8 && photo[2] == 0xff, "%s is not a JPEG", path)
	}
}
