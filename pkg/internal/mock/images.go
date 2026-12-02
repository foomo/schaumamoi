package mock

import (
	"os"
	"path/filepath"
	"runtime"

	"github.com/foomo/schaumamoi/pkg/internal/mock/catalog"
)

// Images returns every generated image keyed by its path relative to FixtureDir: one
// drawing per product. Like Fixtures, it is shared by the generator and the golden test.
// The photos are not generated here: the photos command makes them, and they are committed.
func Images() map[string]string {
	out := map[string]string{}
	for _, item := range catalog.All() {
		out[item.DrawingPath()] = item.SVG()
	}

	return out
}

// Photo reads a committed photo, by its path relative to FixtureDir as catalog.Item.ImagePath
// and persona.Persona.ImagePath give it, so any package's test can copy it into the docs.
func Photo(path string) ([]byte, error) {
	_, file, _, _ := runtime.Caller(0)

	return os.ReadFile(filepath.Join(filepath.Dir(file), FixtureDir, filepath.FromSlash(path)))
}
