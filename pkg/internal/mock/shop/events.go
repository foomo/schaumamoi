package shop

import (
	"math"

	"github.com/foomo/schaumamoi/pkg/internal/mock/catalog"
	"github.com/foomo/sesamy-go/pkg/event/params"
	"github.com/foomo/sesamy-go/pkg/sesamy"
)

// indexed returns a copy of items with Index stamped to the list position, the way GA4
// reports items that were rendered as part of a list.
func indexed(items []catalog.Item) []catalog.Item {
	out := make([]catalog.Item, len(items))
	for i, item := range items {
		item.Index = i
		out[i] = item
	}

	return out
}

// listed returns a copy of items tagged with the list they were surfaced in.
func listed(listID, listName string, items []catalog.Item) []catalog.Item {
	out := make([]catalog.Item, len(items))
	for i, item := range items {
		item.ItemListID = listID
		item.ItemListName = listName
		out[i] = item
	}

	return out
}

// quantity defaults a missing quantity to a single unit.
func quantity(item catalog.Item) float64 {
	if item.Quantity == 0 {
		return 1
	}

	return item.Quantity
}

// value totals the net line values of items, i.e. (price - discount) * quantity.
func value(items []catalog.Item) float64 {
	var total float64
	for _, item := range items {
		total += (item.Price - item.Discount) * quantity(item)
	}

	return round(total)
}

// round trims a monetary value to two decimals, keeping generated fixtures free of
// floating point noise.
func round(v float64) float64 {
	return math.Round(v*100) / 100
}

// --- events ---------------------------------------------------------------------
//
// All four go through sesamy.NewEvent rather than the stock event.New* constructors:
// those pin the item type to params.Item, while these events carry catalog.Item - the type
// the enrichment stage decodes back into once attractors are joined on.

// ViewItemList reports a listing, along with the category, filters and sorting that
// produced it.
func ViewItemList(l Listing) sesamy.Event[ItemListParams] {
	items := listed(l.ID(), l.Name(), l.Items)

	p := ItemListParams{
		ItemListID:     l.ID(),
		ItemListName:   l.Name(),
		Items:          items,
		FilterCategory: l.Category,
		FilterOccasion: l.Filters.Occasion,
		FilterLength:   l.Filters.Length,
		FilterColour:   l.Filters.Colour,
		FilterMaxPrice: l.Filters.MaxPrice,
		SortBy:         l.Sorting.By,
		Personalized:   l.Personalized(),
		TasteSignals:   l.Sorting.Profile.Signals,
		ResultCount:    len(items),
	}

	return sesamy.NewEvent(sesamy.EventNameViewItemList, p)
}

// SelectItem is the shopper opening one entry of a listing.
func SelectItem(l Listing, items ...catalog.Item) sesamy.Event[params.SelectItem[catalog.Item]] {
	return sesamy.NewEvent(sesamy.EventNameSelectItem, params.SelectItem[catalog.Item]{
		ItemListID:   l.ID(),
		ItemListName: l.Name(),
		Items:        listed(l.ID(), l.Name(), items),
	})
}

// ViewItem is a product detail view.
func ViewItem(items ...catalog.Item) sesamy.Event[params.ViewItem[catalog.Item]] {
	return sesamy.NewEvent(sesamy.EventNameViewItem, params.ViewItem[catalog.Item]{
		Currency: catalog.DefaultCurrency,
		Value:    value(items),
		Items:    items,
	})
}

// AddToCart is the shopper putting an item in the cart.
func AddToCart(items ...catalog.Item) sesamy.Event[params.AddToCart[catalog.Item]] {
	return sesamy.NewEvent(sesamy.EventNameAddToCart, params.AddToCart[catalog.Item]{
		Currency: catalog.DefaultCurrency,
		Value:    value(items),
		Items:    items,
	})
}
