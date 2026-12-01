package coviews_test

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/foomo/schaumamoi/pkg/distillery/stills/coviews"
	"github.com/foomo/schaumamoi/pkg/internal/docs"
	"github.com/foomo/schaumamoi/pkg/internal/mock/catalog"
	"github.com/foomo/schaumamoi/pkg/internal/mock/journeys"
	"github.com/foomo/schaumamoi/pkg/internal/mock/persona"
	"github.com/foomo/schaumamoi/pkg/internal/mock/wire"
	"github.com/stretchr/testify/require"
)

type (
	// pair is two products viewed together, and the one persona who likes both.
	pair struct {
		A, B    catalog.Item
		Visits  int
		LikedBy persona.Persona
	}

	// partner is a product viewed with a favourite.
	partner struct {
		Item   catalog.Item
		Visits int
	}

	// viewedWith is what a persona's favourite was viewed with.
	viewedWith struct {
		Who       persona.Persona
		Favourite catalog.Item
		With      []partner
	}

	setting struct{ Name, Value string }
)

// TestExhibit writes the coviews exhibit: the whole test shop's traffic — every persona's
// month, each its own shopper — fed into one coviews still, its pairs, and what each
// persona's favourite was viewed with.
func TestExhibit(t *testing.T) {
	t.Parallel()

	c := coviews.DefaultCoviews
	s := c.New()

	visits := 0
	for _, who := range persona.All() {
		for _, visit := range journeys.History(journeys.Month(who), wire.WithClientID("C-"+strings.ToUpper(who.Name))) {
			visits++

			for _, hit := range visit {
				s.Feed(coviews.Envelope(hit), hit.Events...)
			}
		}
	}

	byID := map[string]catalog.Item{}
	for _, item := range catalog.All() {
		byID[item.ItemID] = item
	}

	// the page says it: every pair is two products one persona likes, and only one — a
	// shopper views what suits them, whatever the department
	var pairs []pair
	for _, p := range s.Distill(coviews.Pairs()) {
		a, b := byID[p.A], byID[p.B]

		var likedBy []persona.Persona
		for _, who := range persona.All() {
			if who.Likes(a, category(a)) && who.Likes(b, category(b)) {
				likedBy = append(likedBy, who)
			}
		}

		require.Len(t, likedBy, 1, "%s and %s are liked by exactly one persona", a.ItemName, b.ItemName)

		pairs = append(pairs, pair{A: a, B: b, Visits: p.Visits, LikedBy: likedBy[0]})
	}

	require.NotEmpty(t, pairs)

	var favourites []viewedWith
	for _, who := range persona.All() {
		fav := who.TopMatch(catalog.All())
		w := viewedWith{Who: who, Favourite: fav}

		for _, p := range s.Distill(coviews.With(fav.ItemID)) {
			item := byID[p.ItemID]
			require.True(t, who.Likes(item, category(item)), "%s's favourite is viewed with what %s likes", who.Name, who.Name)

			w.With = append(w.With, partner{Item: item, Visits: p.Visits})
		}

		require.NotEmpty(t, w.With, "%s's favourite is viewed with something", who.Name)

		favourites = append(favourites, w)
	}

	require.NoError(t, docs.Exhibit("coviews", map[string]any{
		"Settings": []setting{
			{"counts as a view", eventNames(c)},
			{"window", strconv.Itoa(int(c.Window.Hours()/24)) + " days"},
		},
		"Visits":     visits,
		"Views":      s.Len(),
		"Pairs":      pairs,
		"Favourites": favourites,
		"BaseTime":   wire.BaseTime,
	}, nil))

	t.Logf("wrote %s", filepath.Join(docs.Dir(), docs.FragmentDir, "coviews.md"))
}

// category is the products of item's category: what a persona compares it with.
func category(item catalog.Item) []catalog.Item {
	var out []catalog.Item

	for _, other := range catalog.All() {
		if other.Category() == item.Category() {
			out = append(out, other)
		}
	}

	return out
}

func eventNames(c coviews.Coviews) string {
	names := make([]string, 0, len(c.Events))
	for _, e := range c.Events {
		names = append(names, string(e))
	}

	return strings.Join(names, ", ")
}
