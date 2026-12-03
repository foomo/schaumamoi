// Package playground is the test shop as the docs' affinity playground uses it: its
// catalog, category tree and personas as data, and its ranking as a function. It is
// compiled to WebAssembly (main_wasm.go) and called from the browser, so the playground
// ranks with the shop's own code, catalog.Score through shop.Category, and never with a
// copy of it.
package playground

import (
	"fmt"
	"maps"
	"slices"

	"github.com/foomo/schaumamoi/pkg/internal/mock/catalog"
	"github.com/foomo/schaumamoi/pkg/internal/mock/persona"
	"github.com/foomo/schaumamoi/pkg/internal/mock/shop"
	"github.com/foomo/schaumamoi/pkg/personalization"
)

type (
	// Shop is everything the playground shows that does not change while it is used.
	Shop struct {
		Tree       []Node                            `json:"tree"`
		Items      []Item                            `json:"items"`
		Personas   []Persona                         `json:"personas"`
		Dimensions []Dimension                       `json:"dimensions"`
		Weights    map[string]personalization.Vector `json:"weights"` // by category
	}

	// Node is a place in the category tree: All Products, a department, or a category.
	Node struct {
		Name     string `json:"name"`
		Path     string `json:"path"`
		Children []Node `json:"children,omitempty"`
	}

	// Item is a product as the playground shows it.
	Item struct {
		ID          string                 `json:"id"`
		Name        string                 `json:"name"`
		Department  string                 `json:"department"`
		Category    string                 `json:"category"`
		Price       float64                `json:"price"`
		Colour      string                 `json:"colour"`
		Brand       string                 `json:"brand"`
		Description string                 `json:"description"`
		Attractor   personalization.Vector `json:"attractor"`
		Image       string                 `json:"image"`   // the photo
		Drawing     string                 `json:"drawing"` // the SVG the code draws
	}

	// Persona is a shopper whose taste the playground can load.
	Persona struct {
		Name        string                 `json:"name"`
		Description string                 `json:"description"`
		Affinity    personalization.Vector `json:"affinity"`
		Image       string                 `json:"image,omitempty"`
	}

	// Dimension is one slider: a dimension some category weighs, and the departments
	// whose categories weigh it.
	Dimension struct {
		Name        personalization.Dimension `json:"name"`
		Departments []string                  `json:"departments"`
	}

	// Ranked is one product's place in a ranked listing: its id and its score.
	Ranked struct {
		ItemID string                `json:"id"`
		Score  personalization.Value `json:"score"`
	}
)

// Nobody is the shopper the shop knows nothing about: an empty vector, under which every
// product scores the same and a listing keeps the catalog order.
var Nobody = Persona{Name: "Nobody", Description: "a shopper the shop knows nothing about yet", Affinity: personalization.Vector{}}

// Data is the test shop as the playground shows it.
func Data() Shop {
	s := Shop{Weights: map[string]personalization.Vector{}}

	departments := map[string]*Node{}
	root := Node{Name: shop.AllProductsListName, Path: shop.PathAllProducts}
	speakers := map[personalization.Dimension]map[string]bool{}

	for _, item := range catalog.All() {
		department, category := item.ItemCategory, item.Category()

		s.Items = append(s.Items, Item{
			ID: item.ItemID, Name: item.ItemName, Department: department, Category: category,
			Price: item.Price, Colour: item.ItemVariant, Brand: item.ItemBrand,
			Description: item.Description, Attractor: item.Attractor, Image: item.ImagePath(), Drawing: item.DrawingPath(),
		})

		if departments[department] == nil {
			root.Children = append(root.Children, Node{Name: department, Path: shop.PathOf(department)})
			departments[department] = &root.Children[len(root.Children)-1]
		}

		if _, ok := s.Weights[category]; !ok {
			d := departments[department]
			d.Children = append(d.Children, Node{Name: category, Path: shop.PathOf(category)})

			s.Weights[category] = catalog.CategoryWeights(category)
			for dim := range s.Weights[category] {
				if speakers[dim] == nil {
					speakers[dim] = map[string]bool{}
				}

				speakers[dim][department] = true
			}
		}
	}

	s.Tree = []Node{root}

	for _, dim := range slices.Sorted(maps.Keys(speakers)) {
		var by []string
		for _, d := range root.Children {
			if speakers[dim][d.Name] {
				by = append(by, d.Name)
			}
		}

		s.Dimensions = append(s.Dimensions, Dimension{Name: dim, Departments: by})
	}

	for _, p := range persona.All() {
		s.Personas = append(s.Personas, Persona{Name: p.Name, Description: p.Description, Affinity: p.Affinity, Image: p.ImagePath()})
	}

	s.Personas = append(s.Personas, Nobody)

	return s
}

// Rank is the listing at path as the shop ranks it for a shopper with this taste, best
// first, with each product's score in its own category: shop.Category, sorted by
// affinity, unfiltered. A path that is not in the tree is an error.
func Rank(path string, taste personalization.Vector) ([]Ranked, error) {
	if !known(path) {
		return nil, fmt.Errorf("playground: no category at path %q", path)
	}

	listing := shop.Category(path, shop.Filters{}, shop.ByAffinity(shop.Profile{Taste: taste, Signals: 1}))

	out := make([]Ranked, 0, len(listing.Items))
	for _, item := range listing.Items {
		out = append(out, Ranked{ItemID: item.ItemID, Score: catalog.Score(taste, item)})
	}

	return out, nil
}

// known reports whether path is a place in the category tree.
func known(path string) bool {
	if path == shop.PathAllProducts {
		return true
	}

	for _, item := range catalog.All() {
		if shop.PathOf(item.ItemCategory) == path || shop.PathOf(item.Category()) == path {
			return true
		}
	}

	return false
}

// Blend is a taste made of products: the weighted average of their attractors, each
// product counting by its weight. It interpolates between the products, so every value
// stays within the range their attractors span. Weights below zero count as zero; with no
// weight at all the taste is empty, a shopper the shop knows nothing about. An id the
// catalog does not have is an error.
func Blend(weights map[string]float64) (personalization.Vector, error) {
	byID := map[string]catalog.Item{}
	for _, item := range catalog.All() {
		byID[item.ItemID] = item
	}

	var total float64

	sum := map[personalization.Dimension]float64{}

	for _, id := range slices.Sorted(maps.Keys(weights)) {
		item, ok := byID[id]
		if !ok {
			return nil, fmt.Errorf("playground: no product %q", id)
		}

		w := max(weights[id], 0)
		total += w

		for d, v := range item.Attractor {
			sum[d] += w * float64(v)
		}
	}

	out := personalization.Vector{}
	if total == 0 {
		return out, nil
	}

	for d, v := range sum {
		if v != 0 {
			out[d] = personalization.Value(v / total)
		}
	}

	return out, nil
}
