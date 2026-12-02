package shop_test

import (
	"testing"

	"github.com/foomo/schaumamoi/pkg/internal/mock/catalog"
	"github.com/foomo/schaumamoi/pkg/internal/mock/journeys"
	"github.com/foomo/schaumamoi/pkg/internal/mock/persona"
	"github.com/foomo/schaumamoi/pkg/internal/mock/shop"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestValueMatchesItems is the property that makes these mocks usable as aggregation
// input: an event must never report a total that contradicts its own line items.
func TestValueMatchesItems(t *testing.T) {
	t.Parallel()

	products := catalog.All()
	e := shop.AddToCart(products[0], products[4])

	var want float64
	for _, item := range e.Params.Items {
		want += (item.Price - item.Discount) * item.Quantity
	}

	assert.InDelta(t, want, e.Params.Value, 0.01)
}

// TestCategoryTree pins the category listings the tree gives: the department lists
// everything, each category its own rail, and each list id is the category's path through
// the tree.
func TestCategoryTree(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		path string
		want []catalog.Item
	}{
		{shop.PathWomensFashion, catalog.Fashion()},
		{shop.PathDresses, catalog.Dresses()},
		{shop.PathTrousers, catalog.Trousers()},
		{shop.PathHomeDecoration, catalog.HomeDecoration()},
		{shop.PathCushions, inCategory(catalog.HomeDecoration(), catalog.CategoryCushions)},
		{shop.PathLamps, inCategory(catalog.HomeDecoration(), catalog.CategoryLamps)},
		{shop.PathVases, inCategory(catalog.HomeDecoration(), catalog.CategoryVases)},
	} {
		t.Run(tt.path, func(t *testing.T) {
			t.Parallel()

			l := shop.Category(tt.path, shop.Filters{}, shop.Sorting{})
			assert.Equal(t, tt.path, l.ID())
			assert.Equal(t, tt.path, shop.PathOf(l.Category))
			assert.Equal(t, l.Category, l.Name())
			assert.Equal(t, itemIDs(tt.want), itemIDs(l.Items))
		})
	}

	all := shop.Category(shop.PathAllProducts, shop.Filters{}, shop.Sorting{})
	assert.Equal(t, shop.AllProductsListID, all.ID())
	assert.Equal(t, shop.AllProductsListName, all.Name())
	assert.Equal(t, itemIDs(catalog.All()), itemIDs(all.Items))

	assert.Panics(t, func() { shop.Category("womens-fashion/hats", shop.Filters{}, shop.Sorting{}) })

	assert.Len(t, catalog.Dresses(), 72)
	assert.Len(t, catalog.Trousers(), 72)
}

// TestAffinitySort covers the ranking itself: best match first, and stable across runs
// even when scores tie.
func TestAffinitySort(t *testing.T) {
	t.Parallel()

	// a profile that has learned Mira's taste exactly
	ranked := func() shop.Listing {
		return shop.Category(shop.PathWomensFashion, journeys.Section(persona.Mira), shop.ByAffinity(shop.Profile{Taste: persona.Mira.Affinity, Signals: 1}))
	}
	got := ranked().Items

	require.NotEmpty(t, got)

	// The ranking in readable form, so -v says what the order means rather than which
	// ids it happened to produce.
	t.Logf("ranked for %s, %s:", persona.Mira.Name, persona.Mira.Description)

	for i, item := range got {
		t.Logf("  %d. %-26s %s", i+1, item.ItemName, item.Description)
	}

	assert.Equal(t, "TROUSERS_02", got[0].ItemID, "best match should rank first")

	for _, item := range got {
		assert.Equal(t, catalog.OccasionBusiness, item.Occasion())
	}

	want := itemIDs(got)
	for range 20 {
		assert.Equal(t, want, itemIDs(ranked().Items))
	}
}

// TestNeutralProfileKeepsCatalogOrder is where every shopper starts: a profile that has
// learned nothing scores every product the same, and the category listing falls back to
// the catalog order rather than to anything arbitrary.
func TestNeutralProfileKeepsCatalogOrder(t *testing.T) {
	t.Parallel()

	got := shop.Category(shop.PathWomensFashion, shop.Filters{}, shop.Neutral).Items
	assert.Equal(t, itemIDs(catalog.Fashion()), itemIDs(got))
}

// narrowed is the Dresses category listing filtered to festive maxi dresses.
var narrowed = shop.Filters{Occasion: catalog.OccasionFestive, Length: catalog.LengthMaxi}

// TestFilters pins that a category listing is genuinely the output of its category and
// filters, rather than a hand-picked set that could contradict the filters it reports.
func TestFilters(t *testing.T) {
	t.Parallel()

	listing := shop.Category(shop.PathDresses, narrowed, shop.Neutral)
	broad := shop.ViewItemList(shop.Category(shop.PathWomensFashion, shop.Filters{}, shop.Neutral))
	narrow := shop.ViewItemList(listing)

	assert.Equal(t, itemIDs(listing.Items), itemIDs(narrow.Params.Items))
	assert.Empty(t, listing.Items[0].ItemListID, "reporting a category listing leaves its items untouched")

	assert.Equal(t, len(narrow.Params.Items), narrow.Params.ResultCount)
	assert.Subset(t, itemIDs(broad.Params.Items), itemIDs(narrow.Params.Items))
	assert.Less(t, len(narrow.Params.Items), len(broad.Params.Items),
		"the filters should actually narrow the category listing")

	for _, item := range narrow.Params.Items {
		assert.Equal(t, catalog.CategoryDresses, item.Category())
		assert.Equal(t, narrowed.Occasion, item.Occasion())
		assert.Equal(t, narrowed.Length, item.Length())
	}
}

func TestListingQuery(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "length=maxi&occasion=festive&sort=affinity", shop.Category(shop.PathDresses, narrowed, shop.Neutral).Query())
	assert.Equal(t, "sort=affinity", shop.Category(shop.PathWomensFashion, shop.Filters{}, shop.Neutral).Query())
	assert.Equal(t, "occasion=business&sort=affinity", shop.Category(shop.PathWomensFashion, journeys.Section(persona.Kate), shop.Neutral).Query())
	assert.Empty(t, shop.Category(shop.PathWomensFashion, shop.Filters{}, shop.Sorting{}).Query())
}

// inCategory is the items of one category, in their order.
func inCategory(items []catalog.Item, category string) []catalog.Item {
	var out []catalog.Item

	for _, item := range items {
		if item.Category() == category {
			out = append(out, item)
		}
	}

	return out
}

func itemIDs(items []catalog.Item) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.ItemID)
	}

	return out
}
