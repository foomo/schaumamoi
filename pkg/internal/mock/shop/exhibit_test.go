package shop_test

import (
	"path/filepath"
	"testing"

	"github.com/foomo/schaumamoi/pkg/distillery/stills/affinity"
	"github.com/foomo/schaumamoi/pkg/internal/docs"
	"github.com/foomo/schaumamoi/pkg/internal/mock/catalog"
	"github.com/foomo/schaumamoi/pkg/internal/mock/journeys"
	"github.com/foomo/schaumamoi/pkg/internal/mock/persona"
	"github.com/foomo/schaumamoi/pkg/internal/mock/shop"
	"github.com/stretchr/testify/require"
)

type (
	categoryListing struct {
		ID, Name, Query string
		Items           []catalog.Item
	}

	// learned is the Women's Fashion category listing as the shop ranks it for a shopper
	// after one visit. Who is for the reader only: the shop never saw the persona, only the
	// events.
	learned struct {
		Who     persona.Persona
		Signals int
		Items   []catalog.Item
	}
)

// TestExhibit writes the shop exhibit: every category of the tree as a new shopper sees
// it, and the Women's Fashion category listing re-ranked for four shoppers after one
// visit each, by nothing but the vector their events add up to.
func TestExhibit(t *testing.T) {
	t.Parallel()

	var categories []categoryListing
	for _, path := range []string{
		shop.PathAllProducts,
		shop.PathWomensFashion, shop.PathDresses, shop.PathTrousers,
		shop.PathHomeDecoration, shop.PathCushions, shop.PathLamps, shop.PathVases,
	} {
		l := shop.Category(path, shop.Filters{}, shop.Neutral)
		categories = append(categories, categoryListing{ID: l.ID(), Name: l.Name(), Query: l.Query(), Items: l.Items})
	}

	var after []learned

	for _, p := range persona.All() {
		c := affinity.New(nil)
		c.Feed(affinity.Envelope{}, journeys.Buying(p).Events()...)

		l := shop.Category(shop.PathWomensFashion, shop.Filters{}, shop.ByAffinity(shop.Profile{Taste: c.Distill(affinity.DefaultFade.Vector), Signals: c.Len()}))
		after = append(after, learned{Who: p, Signals: c.Len(), Items: l.Items})
	}

	require.NoError(t, docs.Exhibit("shop", map[string]any{
		"Categories": categories,
		"Learned":    after,
	}, nil))

	t.Logf("wrote %s", filepath.Join(docs.Dir(), docs.FragmentDir, "shop.md"))
}
