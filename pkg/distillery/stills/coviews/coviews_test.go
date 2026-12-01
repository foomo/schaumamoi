package coviews_test

import (
	"testing"
	"time"

	"github.com/foomo/schaumamoi/pkg/distillery/stills/coviews"
	"github.com/foomo/schaumamoi/pkg/internal/mock/journeys"
	"github.com/foomo/schaumamoi/pkg/internal/mock/persona"
	"github.com/foomo/sesamy-go/pkg/sesamy"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const day = 24 * time.Hour

var now = time.Date(2026, time.September, 10, 9, 0, 0, 0, time.UTC)

// view is a view as it comes off the wire: its params a plain map, its items ids.
func view(ids ...string) sesamy.Event[any] { return event(sesamy.EventNameViewItem, ids...) }

func event(name sesamy.EventName, ids ...string) sesamy.Event[any] {
	items := make([]any, 0, len(ids))
	for _, id := range ids {
		items = append(items, map[string]any{"item_id": id})
	}

	return sesamy.Event[any]{Name: name, Params: map[string]any{"items": items}}
}

// in is an envelope of the given shopper's session, recorded at t.
func in(client, session string, t time.Time) coviews.Envelope {
	return coviews.Envelope{ClientID: client, SessionID: session, TimestampMicros: t.UnixMicro()}
}

// TestPairsCountVisits: two products count once per visit that viewed both, however
// often and in whichever order; three products in one visit make three pairs.
func TestPairsCountVisits(t *testing.T) {
	t.Parallel()

	s := coviews.DefaultCoviews.New()
	s.Feed(in("x", "1", now), view("B"), view("A"), view("B"), view("C"))
	s.Feed(in("x", "2", now), view("A"))
	s.Feed(in("x", "2", now.Add(time.Hour)), view("B")) // the same visit, an hour later
	s.Feed(in("y", "1", now), view("C"), view("D"))

	assert.Equal(t, []coviews.Pair{
		{A: "A", B: "B", Visits: 2},
		{A: "A", B: "C", Visits: 1},
		{A: "B", B: "C", Visits: 1},
		{A: "C", B: "D", Visits: 1},
	}, s.Distill(coviews.Pairs()))

	assert.Equal(t, []coviews.Partner{{ItemID: "A", Visits: 2}, {ItemID: "C", Visits: 1}}, s.Distill(coviews.With("B")))
	assert.Empty(t, s.Distill(coviews.With("unknown")))
}

// TestVisitIsClientAndSession: GA4 numbers sessions per client, so two shoppers in
// sessions with the same id did not view anything together.
func TestVisitIsClientAndSession(t *testing.T) {
	t.Parallel()

	s := coviews.DefaultCoviews.New()
	s.Feed(in("x", "1", now), view("A"))
	s.Feed(in("y", "1", now), view("B"))
	s.Feed(coviews.Envelope{TimestampMicros: now.UnixMicro()}, view("A"), view("B")) // no session

	assert.Empty(t, s.Distill(coviews.Pairs()))
}

// TestCutKeepsOnlyViews: of a whole journey the still keeps the item views; listings,
// selections and the cart are cut.
func TestCutKeepsOnlyViews(t *testing.T) {
	t.Parallel()

	s := coviews.DefaultCoviews.New()

	views := 0
	for _, hit := range journeys.Buying(persona.Kate) {
		s.Feed(coviews.Envelope(hit), hit.Events...)

		for _, e := range hit.Events {
			if e.Name == sesamy.EventNameViewItem {
				views++
			}
		}
	}

	require.Positive(t, views)
	assert.Equal(t, views, s.Len())
}

// TestWindowDrawsOff: after every feed, views older than the window — measured from the
// batch fed — are drawn off, and the pairs they made with them.
func TestWindowDrawsOff(t *testing.T) {
	t.Parallel()

	c := coviews.Coviews{Events: []sesamy.EventName{sesamy.EventNameViewItem}, Window: 10 * day}

	s := c.New()
	s.Feed(in("x", "old", now.Add(-12*day)), view("A"), view("B"))
	s.Feed(in("x", "new", now), view("A"), view("C"))

	assert.Equal(t, 2, s.Len())
	assert.Equal(t, []coviews.Pair{{A: "A", B: "C", Visits: 1}}, s.Distill(coviews.Pairs()))

	c.Window = 0
	all := c.New()
	all.Feed(in("x", "old", now.Add(-365*day)), view("A"), view("B"))
	all.Feed(in("x", "new", now), view("A"))
	assert.Equal(t, 3, all.Len(), "no window, nothing drawn off")
}

// TestEventsAreConfigurable: what counts as a view is up to the Coviews.
func TestEventsAreConfigurable(t *testing.T) {
	t.Parallel()

	c := coviews.Coviews{Events: []sesamy.EventName{sesamy.EventNameViewItem, sesamy.EventNameSelectItem}}

	s := c.New()
	s.Feed(in("x", "1", now), event(sesamy.EventNameSelectItem, "A"), view("B"), event(sesamy.EventNameAddToCart, "C"))

	assert.Equal(t, []coviews.Pair{{A: "A", B: "B", Visits: 1}}, s.Distill(coviews.Pairs()))
}
