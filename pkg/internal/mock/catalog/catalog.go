package catalog

import (
	"strings"

	"github.com/foomo/gostandards/iso4217"
	"github.com/foomo/schaumamoi/pkg/personalization"
	"github.com/foomo/sesamy-go/pkg/event/params"
)

// DefaultCurrency is the currency every mock event is priced in.
const DefaultCurrency = iso4217.CodeEUR

// The category tree: two departments with their categories below. In fashion, occasion
// and length sit below the category in the GA4 path, so the full path of a dress reads
// Women's Fashion > Dresses > Festive > Maxi; home decoration has no such facets and stops
// at the category, e.g. Home Decoration > Lamps.
//
// Categories are where products are offered: entry points to browse and choose from.
// They are not a signal about the shopper — what the shopper selects, views and buys is.
// Nor do they partition taste: a dress and a pair of trousers are described in largely
// the same dimensions, so taste carries between them, while a lamp shares only some of
// them (modern, classic, minimalistic …) and adds its own (cozy, natural, industrial).
// The sparse personalization.Vector is what expresses that.
const (
	CategoryWomensFashion = "Women's Fashion"
	CategoryDresses       = "Dresses"
	CategoryTrousers      = "Trousers"

	CategoryHomeDecoration = "Home Decoration"
	CategoryCushions       = "Cushions"
	CategoryLamps          = "Lamps"
	CategoryVases          = "Vases"
)

// categoryParent is the tree above, child to parent, which is what turns a category
// into a list path such as womens-fashion/dresses.
var categoryParent = map[string]string{
	CategoryDresses:  CategoryWomensFashion,
	CategoryTrousers: CategoryWomensFashion,

	CategoryCushions: CategoryHomeDecoration,
	CategoryLamps:    CategoryHomeDecoration,
	CategoryVases:    CategoryHomeDecoration,
}

// Occasions a dress is cut for. They double as personalization dimensions, which is what
// lets a persona's taste pick the section it browses.
const (
	OccasionBusiness = "business"
	OccasionFestive  = "festive"
	OccasionCasual   = "casual"
)

// Dress hemlines.
const (
	LengthMini = "mini"
	LengthMidi = "midi"
	LengthMaxi = "maxi"
)

// Trouser leg lengths.
const (
	LengthCropped = "cropped"
	LengthAnkle   = "ankle"
	LengthFull    = "full"
)

// The two labels in the catalog.
const (
	BrandAtelier = "Foomo Atelier"
	BrandStudio  = "Foomo Studio"

	// AtelierFrom is the price at which a dress belongs to the premium label.
	AtelierFrom = 199.0
)

// Affiliation is the store every item is sold by.
const Affiliation = "Foomo Fashion"

// product builds a catalog item. Its place in the tree goes into the GA4 category path —
// Women's Fashion > Category > Occasion > Length — which is the only place it is
// stored; Item.Category, Item.Occasion and Item.Length read it back out.
//
// The description sits next to the attractor in the signature because it is the same
// statement twice: once for a reader, once for the scorer.
func product(category, id, name, occasion, length, colour string, price float64, description string, attractor personalization.Vector) Item {
	brand := BrandStudio
	if price >= AtelierFrom {
		brand = BrandAtelier
	}

	return Item{
		Item: params.Item{
			Affiliation:   Affiliation,
			ItemBrand:     brand,
			ItemCategory:  categoryParent[category],
			ItemCategory2: category,
			ItemCategory3: title(occasion),
			ItemCategory4: title(length),
			ItemID:        id,
			ItemName:      name,
			ItemVariant:   colour,
			Price:         price,
			Quantity:      1,
		},
		Attractor:   attractor,
		Description: description,
	}
}

func dress(id, name, occasion, length, colour string, price float64, description string, attractor personalization.Vector) Item {
	return product(CategoryDresses, id, name, occasion, length, colour, price, description, attractor)
}

func trousers(id, name, occasion, length, colour string, price float64, description string, attractor personalization.Vector) Item {
	return product(CategoryTrousers, id, name, occasion, length, colour, price, description, attractor)
}

// All is everything the shop sells — dresses, trousers, then home decoration — in a
// stable order.
//
// The attractor vectors are chosen so the four personas each land on a different product,
// see TestPersonaTopMatch. A catalog where every taste led to the same product would
// make the generated traffic useless for testing personalization.
//
// Each product also carries a description saying in prose what its vector says in numbers.
// That is what makes a result analyzable without arithmetic: a ranking, or an assertion
// that failed on DRESS_07, can be read back against the taste it was supposed to match.
// The two must be kept in step by hand — the description is documentation of the vector,
// not an input to it.
func All() []Item {
	return append(Fashion(), HomeDecoration()...)
}

// Fashion is the women's fashion department: dresses then trousers.
func Fashion() []Item {
	return append(Dresses(), Trousers()...)
}

// title upper-cases the first letter, for the human readable category path.
func title(v string) string {
	if v == "" {
		return v
	}

	return strings.ToUpper(v[:1]) + v[1:]
}

// homeItem builds a home decoration product. Home items have no occasion or length: their
// GA4 path stops at the category.
func homeItem(category, id, name, colour string, price float64, description string, attractor personalization.Vector) Item {
	return product(category, id, name, "", "", colour, price, description, attractor)
}

// Parent is the category above category in the tree, or "" for a department.
func Parent(category string) string {
	return categoryParent[category]
}
