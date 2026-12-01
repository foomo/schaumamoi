package shop

import (
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/foomo/schaumamoi/pkg/internal/mock/catalog"
	"github.com/foomo/schaumamoi/pkg/personalization"
)

// Sort orders a category listing can be rendered in.
const (
	SortDefault   = ""
	SortPriceAsc  = "price_asc"
	SortPriceDesc = "price_desc"

	// SortAffinity ranks by how well each item matches the shopper's vector, as the
	// affinity still distills it into Sorting.Profile. A neutral one scores everything the
	// same, which leaves the catalog order.
	SortAffinity = "affinity"
)

// Paths are the categories the shop can be browsed by: each category's path through the
// tree. The root, PathAllProducts, is every product the shop sells.
const (
	PathAllProducts = ""

	PathWomensFashion = "womens-fashion"
	PathDresses       = "womens-fashion/dresses"
	PathTrousers      = "womens-fashion/trousers"

	PathHomeDecoration = "home-decoration"
	PathCushions       = "home-decoration/cushions"
	PathLamps          = "home-decoration/lamps"
	PathVases          = "home-decoration/vases"
)

// The category listing at the root of the tree, above both departments.
const (
	AllProductsListID   = "all-products"
	AllProductsListName = "All Products"
)

// Filters are what a shopper narrows a category's listing down by. The zero value
// narrows nothing.
type Filters struct {
	Occasion string
	Length   string
	Colour   string
	MaxPrice float64
}

// Narrowed reports whether any filter is applied on top of the plain category listing.
func (f Filters) Narrowed() bool {
	return f != Filters{}
}

func (f Filters) matches(item catalog.Item) bool {
	switch {
	case f.Occasion != "" && item.Occasion() != f.Occasion:
		return false
	case f.Length != "" && item.Length() != f.Length:
		return false
	case f.Colour != "" && item.ItemVariant != f.Colour:
		return false
	case f.MaxPrice > 0 && item.Price > f.MaxPrice:
		return false
	default:
		return true
	}
}

// Sorting is how a category listing is ordered: By one of the Sort constants, and for
// SortAffinity, the profile the shop has learned for this shopper.
type Sorting struct {
	By      string
	Profile Profile
}

// ByAffinity ranks a category listing by what the shop has learned of the shopper so far.
func ByAffinity(p Profile) Sorting {
	return Sorting{By: SortAffinity, Profile: p}
}

// Neutral is how every category ranks for a new shopper: personalized, with nothing to
// go on yet, which leaves the catalog order.
var Neutral = ByAffinity(Profile{})

// Listing is what the shop renders for a category: its items, after the filters, in the
// sorting's order, along with how it was asked for.
type Listing struct {
	// Path is the category's path through the tree, PathAllProducts for the root.
	Path string
	// Category is the category's name, "" for the root.
	Category string
	Filters  Filters
	Sorting  Sorting
	Items    []catalog.Item
}

// Category is the listing of the category at path, narrowed by filters and ordered by
// sorting. Its items always come from the catalog, never hand-picked, so a fixture
// cannot report items that contradict the filters it claims. It panics on a path that
// is not in the tree: the paths are the constants above, or PathOf a category.
func Category(path string, filters Filters, sorting Sorting) Listing {
	category, ok := categoryAt(path)
	if !ok {
		panic(fmt.Sprintf("shop: no category at path %q", path))
	}

	items := make([]catalog.Item, 0, len(catalog.All()))

	for _, item := range catalog.All() {
		if (category == "" || inCategory(item, category)) && filters.matches(item) {
			items = append(items, item)
		}
	}

	switch sorting.By {
	case SortPriceAsc:
		sort.SliceStable(items, func(i, j int) bool { return items[i].Price < items[j].Price })
	case SortPriceDesc:
		sort.SliceStable(items, func(i, j int) bool { return items[i].Price > items[j].Price })
	case SortAffinity:
		byAffinity(items, sorting.Profile)
	}

	return Listing{Path: path, Category: category, Filters: filters, Sorting: sorting, Items: items}
}

// PathOf is the path of a category through the tree, e.g. womens-fashion/dresses for
// Dresses.
func PathOf(category string) string {
	if category == "" {
		return PathAllProducts
	}

	path := slug(category)
	for parent := catalog.Parent(category); parent != ""; parent = catalog.Parent(parent) {
		path = slug(parent) + "/" + path
	}

	return path
}

// categoryAt is the category whose path is path: one of the categories the catalog's
// products sit in, department or below.
func categoryAt(path string) (string, bool) {
	if path == PathAllProducts {
		return "", true
	}

	for _, item := range catalog.All() {
		for _, category := range []string{item.ItemCategory, item.ItemCategory2} {
			if PathOf(category) == path {
				return category, true
			}
		}
	}

	return "", false
}

// inCategory reports whether item sits in category, its own or its department.
func inCategory(item catalog.Item, category string) bool {
	return item.ItemCategory == category || item.ItemCategory2 == category
}

// byAffinity ranks best match first. Equal scores fall back to the item id: without
// that tie-break the order of two equally good products would be arbitrary and the
// generated fixtures would not be reproducible — and under a neutral profile, where every
// score is equal, it is the whole order.
func byAffinity(items []catalog.Item, p Profile) {
	scores := make(map[string]personalization.Value, len(items))
	for _, item := range items {
		scores[item.ItemID] = catalog.Score(p.Taste, item)
	}

	sort.SliceStable(items, func(i, j int) bool {
		if scores[items[i].ItemID] != scores[items[j].ItemID] {
			return scores[items[i].ItemID] > scores[items[j].ItemID]
		}

		return items[i].ItemID < items[j].ItemID
	})
}

// Personalized reports whether the category listing is ranked by the shopper's learned
// taste — even a neutral one: the first category listing a new shopper sees is
// personalized, the shop just has nothing to go on yet.
func (l Listing) Personalized() bool {
	return l.Sorting.By == SortAffinity
}

// ID is the identifier of the category listing: the category's path, or all-products for
// the root. Filters deliberately stay out of it: they travel as their own fields, so a
// consumer can aggregate over them without having to parse a string back apart.
func (l Listing) ID() string {
	if l.Path == PathAllProducts {
		return AllProductsListID
	}

	return l.Path
}

// Name is the human readable name of the category listing.
func (l Listing) Name() string {
	if l.Category == "" {
		return AllProductsListName
	}

	return l.Category
}

// Query renders the filters and sorting the way a storefront would put them in a URL,
// e.g. "occasion=festive&sort=affinity". The category is the path, not part of it.
func (l Listing) Query() string {
	values := url.Values{}

	if l.Filters.Occasion != "" {
		values.Set("occasion", l.Filters.Occasion)
	}

	if l.Filters.Length != "" {
		values.Set("length", l.Filters.Length)
	}

	if l.Filters.Colour != "" {
		values.Set("colour", l.Filters.Colour)
	}

	if l.Filters.MaxPrice > 0 {
		values.Set("max_price", strconv.FormatFloat(l.Filters.MaxPrice, 'f', -1, 64))
	}

	if l.Sorting.By != SortDefault {
		values.Set("sort", l.Sorting.By)
	}

	return values.Encode()
}

// slug is a category name as a path segment: "Women's Fashion" becomes womens-fashion.
func slug(v string) string {
	return strings.ToLower(strings.NewReplacer(" ", "-", "'", "").Replace(v))
}

// ItemListParams are the params of a view_item_list event, extended with the category,
// filters and sorting the category listing was produced by.
//
// sesamy.Event[P] is generic over any param type, and sesamy-go documents pairing a
// custom struct with a built-in event name ("Custom typed params" in its events guide),
// so this needs no library support.
//
// Two constraints shape the struct:
//
//   - Filter fields are flat scalars. mpv2encode.GTag routes unknown params into ep./epn.
//     by runtime type and stringifies anything else with %v, so a nested value would
//     degrade to "[{...}]" on the gtag wire.
//   - Nothing is embedded here. Fields are spelled out so that both encoding/json and
//     sesamy.Decode see the same shape - mapstructure does not inline an untagged
//     embedded field, which is the trap catalog.Item documents.
type ItemListParams struct {
	ItemListID   string         `json:"item_list_id,omitempty"`
	ItemListName string         `json:"item_list_name,omitempty"`
	Items        []catalog.Item `json:"items,omitempty"`

	FilterOccasion string  `json:"filter_occasion,omitempty"`
	FilterLength   string  `json:"filter_length,omitempty"`
	FilterColour   string  `json:"filter_colour,omitempty"`
	FilterMaxPrice float64 `json:"filter_max_price,omitempty"`
	SortBy         string  `json:"sort_by,omitempty"`
	Personalized   bool    `json:"personalized,omitempty"`
	// TasteSignals is how many interactions the ranking was learned from: zero is the
	// neutral ranking a new shopper starts with. No omitempty, so the zero shows.
	TasteSignals int `json:"taste_signals"`
	ResultCount  int `json:"result_count,omitempty"`
}
