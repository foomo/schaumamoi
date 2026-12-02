package playground_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/foomo/schaumamoi/pkg/internal/docs"
	"github.com/foomo/schaumamoi/pkg/internal/mock"
	"github.com/foomo/schaumamoi/pkg/internal/mock/catalog"
	"github.com/foomo/schaumamoi/pkg/internal/mock/persona"
	"github.com/foomo/schaumamoi/pkg/internal/mock/shop"
	"github.com/foomo/schaumamoi/pkg/internal/playground"
	"github.com/foomo/schaumamoi/pkg/personalization"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// paths is every place in the tree Data offers.
func paths(nodes []playground.Node) []string {
	var out []string
	for _, n := range nodes {
		out = append(out, n.Path)
		out = append(out, paths(n.Children)...)
	}

	return out
}

// TestRankIsTheShops: for every persona, Nobody included, and every place in the tree,
// Rank is the shop's own affinity ranking, each product scored by catalog.Score.
func TestRankIsTheShops(t *testing.T) {
	t.Parallel()

	all := paths(playground.Data().Tree)
	require.Equal(t, []string{
		shop.PathAllProducts,
		shop.PathWomensFashion, shop.PathDresses, shop.PathTrousers,
		shop.PathHomeDecoration, shop.PathCushions, shop.PathLamps, shop.PathVases,
	}, all)

	byID := map[string]catalog.Item{}
	for _, item := range catalog.All() {
		byID[item.ItemID] = item
	}

	for _, p := range append(persona.All(), persona.Persona{Name: "Nobody"}) {
		for _, path := range all {
			got, err := playground.Rank(path, p.Affinity)
			require.NoError(t, err)

			listing := shop.Category(path, shop.Filters{}, shop.ByAffinity(shop.Profile{Taste: p.Affinity, Signals: 1}))
			require.Len(t, got, len(listing.Items), "%s on %q", p.Name, path)

			for i, item := range listing.Items {
				assert.Equal(t, item.ItemID, got[i].ItemID, "%s on %q, place %d", p.Name, path, i+1)
				assert.Equal(t, catalog.Score(p.Affinity, byID[got[i].ItemID]), got[i].Score)
			}
		}
	}
}

// TestRankRejectsUnknownPaths: a path the tree does not have is an error, not the shop's
// panic, since it comes from the browser.
func TestRankRejectsUnknownPaths(t *testing.T) {
	t.Parallel()

	_, err := playground.Rank("womens-fashion/hats", personalization.Vector{})
	require.Error(t, err)
}

// TestDataIsComplete: every product and persona is there, Nobody last, and the sliders
// cover every dimension any category weighs, each with the departments that weigh it.
func TestDataIsComplete(t *testing.T) {
	t.Parallel()

	d := playground.Data()

	require.Len(t, d.Items, len(catalog.All()))
	require.Len(t, d.Personas, len(persona.All())+1)
	assert.Equal(t, playground.Nobody.Name, d.Personas[len(d.Personas)-1].Name)

	sliders := map[personalization.Dimension][]string{}
	for _, dim := range d.Dimensions {
		require.NotEmpty(t, dim.Departments, "%s is weighed somewhere", dim.Name)
		sliders[dim.Name] = dim.Departments
	}

	for category, weights := range d.Weights {
		for dim := range weights {
			assert.Contains(t, sliders, dim, "%s weighs %s", category, dim)
		}
	}

	for _, item := range d.Items {
		assert.Contains(t, d.Weights, item.Category, "%s has weights", item.ID)
		for dim := range item.Attractor {
			assert.Contains(t, sliders[dim], item.Department, "%s: a slider moves %s for its department", item.ID, dim)
		}
	}
}

// TestPlaygroundImages writes the images the playground shows, so the page does not
// depend on the catalog's and personas' exhibits having run. The drawings come from
// the code; the photos, where the photos command has made one, are copied from the mock's
// testdata, next to the drawing they stand in for.
func TestPlaygroundImages(t *testing.T) {
	t.Parallel()

	for _, item := range catalog.All() {
		require.NoError(t, docs.Image(item.ImagePath(), []byte(item.SVG())))
		copyPhoto(t, item.ImagePath())
	}

	for _, p := range persona.All() {
		require.NoError(t, docs.Image(p.ImagePath(), []byte(p.SVG())))
		copyPhoto(t, p.ImagePath())
	}
}

// copyPhoto copies the photo that stands in for a drawing, if the photos command has made
// one, from the mock's testdata to the docs, next to the drawing.
func copyPhoto(t *testing.T, drawing string) {
	t.Helper()

	photo := strings.TrimSuffix(drawing, ".svg") + ".jpg"

	jpg, err := os.ReadFile(filepath.Join("..", "mock", mock.FixtureDir, filepath.FromSlash(photo)))
	if errors.Is(err, fs.ErrNotExist) {
		return
	}

	require.NoError(t, err)
	require.NoError(t, docs.Image(photo, jpg))
}
