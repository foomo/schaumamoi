package playground_test

import (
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
// depend on the catalog's and personas' exhibits having run: every product's photo and
// drawing, and every persona's photo.
func TestPlaygroundImages(t *testing.T) {
	t.Parallel()

	for _, item := range catalog.All() {
		require.NoError(t, docs.Image(item.DrawingPath(), []byte(item.SVG())))
		copyPhoto(t, item.ImagePath())
	}

	for _, p := range persona.All() {
		copyPhoto(t, p.ImagePath())
	}
}

// copyPhoto copies a committed photo from the mock's testdata to the docs.
func copyPhoto(t *testing.T, path string) {
	t.Helper()

	photo, err := mock.Photo(path)
	require.NoError(t, err, "%s is missing: run mise run photos", path)
	require.NoError(t, docs.Image(path, photo))
}

// TestBlend: a taste made of products is the weighted average of their attractors: one
// product is its own attractor, two at equal weight meet halfway, a weight of zero leaves a
// product out, and no weight at all leaves the taste empty.
func TestBlend(t *testing.T) {
	t.Parallel()

	a, b := catalog.Dresses()[0], catalog.Trousers()[9]

	one, err := playground.Blend(map[string]float64{a.ItemID: 0.4})
	require.NoError(t, err)
	sameVector(t, a.Attractor, one, "one product, whatever its weight, is its own attractor")

	half, err := playground.Blend(map[string]float64{a.ItemID: 1, b.ItemID: 1})
	require.NoError(t, err)

	for _, d := range []personalization.Dimension{"business", "casual", "minimalistic"} {
		assert.InDelta(t, float64(a.Attractor[d]+b.Attractor[d])/2, float64(half[d]), 1e-6, "%s meets halfway", d)
	}

	quarter, err := playground.Blend(map[string]float64{a.ItemID: 3, b.ItemID: 1})
	require.NoError(t, err)
	assert.InDelta(t, float64(3*a.Attractor["business"]+b.Attractor["business"])/4, float64(quarter["business"]), 1e-6)

	left, err := playground.Blend(map[string]float64{a.ItemID: 1, b.ItemID: 0})
	require.NoError(t, err)
	sameVector(t, a.Attractor, left, "a weight of zero leaves a product out")

	empty, err := playground.Blend(map[string]float64{a.ItemID: 0})
	require.NoError(t, err)
	assert.Empty(t, empty)

	none, err := playground.Blend(nil)
	require.NoError(t, err)
	assert.Empty(t, none)

	_, err = playground.Blend(map[string]float64{"DRESS_99": 1})
	require.Error(t, err)
}

// sameVector asserts two vectors name the same dimensions with values equal to float32 noise.
func sameVector(t *testing.T, want, got personalization.Vector, msg string) {
	t.Helper()

	require.Len(t, got, len(want), msg)

	for d, v := range want {
		assert.InDelta(t, float64(v), float64(got[d]), 1e-6, "%s: %s", msg, d)
	}
}
