package popularity_test

import (
	"testing"
	"time"

	"github.com/foomo/schaumamoi/pkg/distillery/stills/popularity"
	"github.com/foomo/schaumamoi/pkg/internal/mock/journeys"
	"github.com/foomo/schaumamoi/pkg/internal/mock/persona"
	"github.com/foomo/sesamy-go/pkg/sesamy"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const day = 24 * time.Hour

var now = time.Date(2026, time.September, 10, 9, 0, 0, 0, time.UTC)

// event is a choice as it comes off the wire: its params a plain map, its items ids.
func event(name sesamy.EventName, ids ...string) sesamy.Event[any] {
	items := make([]any, 0, len(ids))
	for _, id := range ids {
		items = append(items, map[string]any{"item_id": id})
	}

	return sesamy.Event[any]{Name: name, Params: map[string]any{"items": items}}
}

// at is an envelope recorded at t, in the given session.
func at(t time.Time, session string) popularity.Envelope {
	return popularity.Envelope{TimestampMicros: t.UnixMicro(), SessionID: session}
}

// TestChoicesCountByKind pins the weights: a selection, a view and an add to cart count
// differently, an event with several items counts for each, and the default weighs the
// cart most.
func TestChoicesCountByKind(t *testing.T) {
	t.Parallel()

	p := popularity.Popularity{Weights: map[sesamy.EventName]float64{
		sesamy.EventNameSelectItem: 1, sesamy.EventNameViewItem: 2, sesamy.EventNameAddToCart: 5,
	}}

	s := p.New()
	s.Feed(at(now, "a"),
		event(sesamy.EventNameSelectItem, "A"),
		event(sesamy.EventNameViewItem, "B"),
		event(sesamy.EventNameAddToCart, "C", "A"),
	)

	assert.Equal(t, map[string]float64{"A": 6, "B": 2, "C": 5}, s.Distill(p.Scores(now)))

	w := popularity.DefaultPopularity.Weights
	assert.Greater(t, w[sesamy.EventNameAddToCart], w[sesamy.EventNameViewItem])
	assert.Greater(t, w[sesamy.EventNameViewItem], w[sesamy.EventNameSelectItem])
}

// TestCutKeepsOnlyChoices: of a whole journey the still keeps the selections, views and
// carts. Category listings show products, but what the shop offered is not popularity.
func TestCutKeepsOnlyChoices(t *testing.T) {
	t.Parallel()

	s := popularity.DefaultPopularity.New()
	journey := journeys.Buying(persona.Kate)

	choices := 0
	for _, hit := range journey {
		s.Feed(popularity.Envelope(hit), hit.Events...)
		for _, e := range hit.Events {
			if e.Name != sesamy.EventNameViewItemList {
				choices++
			}
		}
	}

	assert.Equal(t, choices, s.Len())
	assert.NotEmpty(t, s.Distill(popularity.DefaultPopularity.Scores(now)), "the test shop's items are read")
}

// TestHalfLife pins the fade: a choice counts in full now, half after one half-life, a
// quarter after two, and in full again with no half-life at all.
func TestHalfLife(t *testing.T) {
	t.Parallel()

	p := popularity.Popularity{Weights: map[sesamy.EventName]float64{sesamy.EventNameAddToCart: 4}, HalfLife: 7 * day}

	s := p.New()
	s.Feed(at(now, "a"), event(sesamy.EventNameAddToCart, "now"))
	s.Feed(at(now.Add(-7*day), "a"), event(sesamy.EventNameAddToCart, "week"))
	s.Feed(at(now.Add(-14*day), "a"), event(sesamy.EventNameAddToCart, "fortnight"))
	s.Feed(at(now.Add(day), "a"), event(sesamy.EventNameAddToCart, "later"))

	got := s.Distill(p.Scores(now))
	assert.InDelta(t, 4, got["now"], 1e-9)
	assert.InDelta(t, 2, got["week"], 1e-9)
	assert.InDelta(t, 1, got["fortnight"], 1e-9)
	assert.InDelta(t, 4, got["later"], 1e-9, "a choice from after now counts in full")

	p.HalfLife = 0
	assert.InDelta(t, 4, s.Distill(p.Scores(now))["fortnight"], 1e-9, "no half-life, no fade")
}

// TestWindowDrawsOff: after every feed, choices older than the window — measured from the
// batch fed — are drawn off. With no window, everything is kept.
func TestWindowDrawsOff(t *testing.T) {
	t.Parallel()

	p := popularity.Popularity{Weights: map[sesamy.EventName]float64{sesamy.EventNameSelectItem: 1}, Window: 10 * day}

	s := p.New()
	s.Feed(at(now.Add(-12*day), "a"), event(sesamy.EventNameSelectItem, "old"))
	s.Feed(at(now.Add(-5*day), "b"), event(sesamy.EventNameSelectItem, "recent"))
	assert.Equal(t, 2, s.Len(), "the old choice is 7 days older than this batch: still in the window")

	s.Feed(at(now, "c"), event(sesamy.EventNameSelectItem, "new"))
	assert.Equal(t, 2, s.Len())
	assert.Equal(t, map[string]float64{"recent": 1, "new": 1}, s.Distill(p.Scores(now)))

	s.Feed(popularity.Envelope{}, event(sesamy.EventNameSelectItem, "timeless"))
	assert.NotContains(t, s.Distill(p.Scores(now)), "timeless", "a choice without a time is infinitely old")

	p.Window = 0
	all := p.New()
	all.Feed(at(now.Add(-365*day), "a"), event(sesamy.EventNameSelectItem, "ancient"))
	all.Feed(at(now, "b"), event(sesamy.EventNameSelectItem, "new"))
	assert.Equal(t, 2, all.Len(), "no window, nothing drawn off")
}

// TestSessionsDoNotMatter: the same choices score the same whether they were made in one
// visit or in many.
func TestSessionsDoNotMatter(t *testing.T) {
	t.Parallel()

	p := popularity.DefaultPopularity
	one, many := p.New(), p.New()

	for i, id := range []string{"A", "B", "A", "C"} {
		e := event(sesamy.EventNameAddToCart, id)
		one.Feed(at(now.Add(-time.Duration(i)*day), "same"), e)
		many.Feed(at(now.Add(-time.Duration(i)*day), string(rune('a'+i))), e)
	}

	assert.Equal(t, one.Distill(p.Scores(now)), many.Distill(p.Scores(now)))
}

// TestRankingIsOrdered: most popular first, ties broken by item id so the order is stable.
func TestRankingIsOrdered(t *testing.T) {
	t.Parallel()

	p := popularity.Popularity{Weights: map[sesamy.EventName]float64{sesamy.EventNameSelectItem: 1, sesamy.EventNameAddToCart: 3}}

	s := p.New()
	s.Feed(at(now, "a"),
		event(sesamy.EventNameSelectItem, "B"),
		event(sesamy.EventNameSelectItem, "A"),
		event(sesamy.EventNameAddToCart, "C"),
	)

	got := s.Distill(p.Ranking(now))
	require.Len(t, got, 3)
	assert.Equal(t, []popularity.Ranked{{ItemID: "C", Score: 3}, {ItemID: "A", Score: 1}, {ItemID: "B", Score: 1}}, got)
}
