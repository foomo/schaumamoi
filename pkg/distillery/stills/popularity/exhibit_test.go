package popularity_test

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/foomo/schaumamoi/pkg/distillery/stills/popularity"
	"github.com/foomo/schaumamoi/pkg/internal/docs"
	"github.com/foomo/schaumamoi/pkg/internal/mock/catalog"
	"github.com/foomo/schaumamoi/pkg/internal/mock/journeys"
	"github.com/foomo/schaumamoi/pkg/internal/mock/persona"
	"github.com/foomo/schaumamoi/pkg/internal/mock/wire"
	"github.com/stretchr/testify/require"
)

type (
	// place is one product's place in a ranking, with the product for its picture.
	place struct {
		Rank  int
		Item  catalog.Item
		Score float64
		Width float64 // the score as a share of the first's, for the bar
	}

	setting struct{ Name, Value string }
)

// shown is how many products each ranking shows.
const shown = 12

// TestExhibit writes the popularity exhibit: the whole test shop's traffic — every
// persona's month, each its own shopper — fed into one popularity still, ranked with the
// default fade and without any, and what a shorter window draws off.
func TestExhibit(t *testing.T) {
	t.Parallel()

	p := popularity.DefaultPopularity
	s := shopWide(p)

	flat := p
	flat.HalfLife = 0

	short := p
	short.Window = 14 * 24 * time.Hour
	bounded := shopWide(short)

	byID := map[string]catalog.Item{}
	for _, item := range catalog.All() {
		byID[item.ItemID] = item
	}

	// the page says it: every persona keeps choosing its favourite, so the four favourites
	// lead the ranking, faded or not
	for _, ranking := range [][]popularity.Ranked{s.Distill(p.Ranking(wire.BaseTime)), s.Distill(flat.Ranking(wire.BaseTime))} {
		var top []string
		for _, r := range ranking[:len(persona.All())] {
			top = append(top, r.ItemID)
		}

		for _, who := range persona.All() {
			require.Contains(t, top, who.TopMatch(catalog.All()).ItemID, "%s's favourite leads", who.Name)
		}
	}

	require.NoError(t, docs.Exhibit("popularity", map[string]any{
		"Settings": []setting{
			{"select_item", "×" + num(p.Weights["select_item"])},
			{"view_item", "×" + num(p.Weights["view_item"])},
			{"add_to_cart", "×" + num(p.Weights["add_to_cart"])},
			{"half-life", days(p.HalfLife)},
			{"window", days(p.Window)},
		},
		"Choices":  s.Len(),
		"Faded":    places(t, s.Distill(p.Ranking(wire.BaseTime)), byID),
		"Flat":     places(t, s.Distill(flat.Ranking(wire.BaseTime)), byID),
		"Short":    days(short.Window),
		"Kept":     bounded.Len(),
		"BaseTime": wire.BaseTime,
	}, nil))

	t.Logf("wrote %s", filepath.Join(docs.Dir(), docs.FragmentDir, "popularity.md"))
}

// shopWide is one popularity still fed every persona's month, each as its own shopper,
// request by request in the order they were sent.
func shopWide(p popularity.Popularity) *popularity.Still {
	var all []wire.Session
	for _, who := range persona.All() {
		all = append(all, journeys.History(journeys.Month(who), wire.WithClientID("C-"+strings.ToUpper(who.Name)))...)
	}

	s := p.New()
	for _, session := range all {
		for _, hit := range session {
			s.Feed(popularity.Envelope(hit), hit.Events...)
		}
	}

	return s
}

// places is the top of a ranking with the products it names.
func places(t *testing.T, ranking []popularity.Ranked, byID map[string]catalog.Item) []place {
	t.Helper()

	require.NotEmpty(t, ranking)

	out := make([]place, 0, shown)
	for i, r := range ranking[:min(shown, len(ranking))] {
		item, ok := byID[r.ItemID]
		require.True(t, ok, "unknown item %q", r.ItemID)
		out = append(out, place{Rank: i + 1, Item: item, Score: r.Score, Width: 100 * r.Score / ranking[0].Score})
	}

	return out
}

func days(d time.Duration) string { return num(d.Hours()/24) + " days" }

// num formats a number as short as it goes: 2, 0.5, 28.
func num(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
