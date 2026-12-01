package affinity_test

import (
	"slices"
	"testing"
	"time"

	"github.com/foomo/schaumamoi/pkg/distillery/recipes/visits"
	"github.com/foomo/schaumamoi/pkg/distillery/stills/affinity"
	"github.com/foomo/schaumamoi/pkg/internal/mock/catalog"
	"github.com/foomo/schaumamoi/pkg/internal/mock/journeys"
	"github.com/foomo/schaumamoi/pkg/internal/mock/persona"
	"github.com/foomo/schaumamoi/pkg/internal/mock/shop"
	"github.com/foomo/schaumamoi/pkg/internal/mock/wire"
	"github.com/foomo/schaumamoi/pkg/personalization"
	"github.com/foomo/sesamy-go/pkg/sesamy"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// What the affinity still reads from traffic: the shopper's persona back out of a visit
// or a month, per category, through a drift, a detour and a consent cut, flat and
// decayed. The tests feed it the test shop's journeys, request by request.

// itemsParams is the one thing every ecommerce event has in common. Decoding into
// catalog.Item keeps the attractor and, in memory, the category — see TestItemDecode for why
// the GA4 fields come back zeroed off the wire.
type itemsParams struct {
	Items []catalog.Item `json:"items"`
}

func only(names ...sesamy.EventName) affinity.Cut {
	return func(_ affinity.Envelope, e sesamy.Event[any]) bool {
		for _, name := range names {
			if e.Name == name {
				return true
			}
		}

		return false
	}
}

// kateJourney is the stream the still will actually see: heterogeneous GA4 events
// type-erased to sesamy.Event[any], as sesamy-go hands them downstream.
func kateJourney() []sesamy.Event[any] {
	return journeys.Buying(persona.Kate).Events()
}

// nearestIn is the product of one category that ranks first for a taste: how that
// category's listing would open for it. It ranks with the shop's own scorer,
// catalog.Score — the taste weighed by the category's weights — through
// Persona.TopMatch. With category listings cut and choices weighed as the shop weighs
// them, a flat affinity is the shop's profile, so this is exactly the category listing
// the shop would show. Cosine stays for comparing a taste with a persona, where the
// magnitude must not count; for ranking it disagrees with the shop on near ties — the
// sequin flares and the velvet palazzo, for Sofia.
func nearestIn(aff personalization.Vector, category string) catalog.Item {
	return persona.Persona{Affinity: aff}.TopMatch(shop.Category(shop.PathOf(category), shop.Filters{}, shop.Sorting{}).Items)
}

// touchedCategories are the categories of the products a shopper selected, viewed or put
// in the cart, in the order first touched. Category listings do not count: a category the
// shopper only scrolled through is one it was offered, not one it chose from.
func touchedCategories(t *testing.T, events []sesamy.Event[any]) []string {
	t.Helper()

	var out []string

	for _, e := range events {
		if _, ok := affinity.Weights[e.Name]; !ok {
			continue
		}

		var p itemsParams
		require.NoError(t, e.DecodeParams(&p))

		for _, item := range p.Items {
			if !slices.Contains(out, item.Category()) {
				out = append(out, item.Category())
			}
		}
	}

	return out
}

// assertPerCategory reads a distilled taste against the persona that produced the events,
// one category at a time, in every category the shopper chose from: there, the product
// the taste ranks first must be one the persona likes — within persona.GoodEnough of its
// favourite in that category. Not the favourite itself: the shopper does not always open
// its favourite, and the still can only know what it did open. Categories the shopper
// was only offered are not asserted — the still has nothing of theirs to go on.
func assertPerCategory(t *testing.T, aff personalization.Vector, want persona.Persona, events []sesamy.Event[any]) {
	t.Helper()

	touched := touchedCategories(t, events)
	require.NotEmpty(t, touched)

	for _, category := range touched {
		items := shop.Category(shop.PathOf(category), shop.Filters{}, shop.Sorting{}).Items
		got := nearestIn(aff, category)

		assert.True(t, want.Likes(got, items), "%s for %s: %s ranks first, which %s does not like", category, want.Name, got.ItemName, want.Name)
	}
}

// byName counts kept events by name: what a cut let in, at a glance.
func byName(events []affinity.Infused) map[sesamy.EventName]int {
	out := map[sesamy.EventName]int{}
	for _, e := range events {
		out[e.Event.Name]++
	}

	return out
}

// purchased is the item the journey put in the cart.
func purchased(t *testing.T, events []sesamy.Event[any]) catalog.Item {
	t.Helper()

	for _, e := range events {
		if e.Name != sesamy.EventNameAddToCart {
			continue
		}

		var p itemsParams
		require.NoError(t, e.DecodeParams(&p))
		require.Len(t, p.Items, 1)

		return p.Items[0]
	}

	require.FailNow(t, "journey has no add_to_cart")

	return catalog.Item{}
}

// TestAffinityRecoversPersona is the use case: the affinity folded out of a shopper's
// stream must sit closer to the taste that generated the stream than to any other.
func TestAffinityRecoversPersona(t *testing.T) {
	t.Parallel()

	for _, who := range persona.All() {
		t.Run(who.Name, func(t *testing.T) {
			t.Parallel()

			p := affinity.New(nil)
			p.Feed(affinity.Envelope{}, journeys.Buying(who).Events()...)

			aff := p.Distill(affinity.Flat)
			assert.Equal(t, who.Name, nearestPersona(aff).Name)

			own := aff.Cosine(who.Affinity)
			for _, other := range persona.All() {
				if other.Name == who.Name {
					continue
				}

				assert.Greater(t, own, aff.Cosine(other.Affinity), "closer to %s than to %s", other.Name, who.Name)
			}
		})
	}
}

// TestAffinityNearestItemIsPurchase measures the other distance, per category: in every
// category the shopper chose from — dresses, trousers, and one in home decoration — the
// product the distilled taste ranks first is one the persona likes.
func TestAffinityNearestItemIsPurchase(t *testing.T) {
	t.Parallel()

	for _, who := range persona.All() {
		t.Run(who.Name, func(t *testing.T) {
			t.Parallel()

			events := journeys.Buying(who).Events()

			p := affinity.New(nil)
			p.Feed(affinity.Envelope{}, events...)

			got := p.Distill(affinity.Flat)
			assertPerCategory(t, got, who, events)

		})
	}
}

// TestFeedAppliesCut pins the affinity still's positive cut: of a whole journey it keeps
// only the choices — no category listing gets in — and those alone say who the
// shopper is. A cut handed to newAffinityStill narrows that further, never widens it.
func TestFeedAppliesCut(t *testing.T) {
	t.Parallel()

	p := affinity.New(nil)
	p.Feed(affinity.Envelope{}, kateJourney()...)

	assert.Equal(t, 10, p.Len())
	assert.Equal(t, map[sesamy.EventName]int{
		sesamy.EventNameSelectItem: 7,
		sesamy.EventNameViewItem:   2,
		sesamy.EventNameAddToCart:  1,
	}, p.Distill(byName))
	assert.Equal(t, persona.Kate.Name, nearestPersona(p.Distill(affinity.Flat)).Name)

	carts := affinity.New(only(sesamy.EventNameAddToCart, sesamy.EventNameViewItemList))
	carts.Feed(affinity.Envelope{}, kateJourney()...)
	assert.Equal(t, map[sesamy.EventName]int{sesamy.EventNameAddToCart: 1}, carts.Distill(byName), "an extra cut cannot let category listings back in")
}

// choicesIn is what the affinity still keeps of events: the choices, in order.
func choicesIn(events []sesamy.Event[any]) []sesamy.Event[any] {
	var out []sesamy.Event[any]

	for _, e := range events {
		if affinity.Choices(affinity.Envelope{}, e) {
			out = append(out, e)
		}
	}

	return out
}

const week = 7 * 24 * time.Hour

// TestStampReadsEnvelopeTime pins where recency comes from: every event carries the time
// of the request it was sent in — a visit's requests follow each other in time, so its
// events do too — and an event added with a zero envelope carries the zero time.
func TestStampReadsEnvelopeTime(t *testing.T) {
	t.Parallel()

	earlier, later := wire.BaseTime.Add(-week), wire.BaseTime

	p := affinity.New(nil)
	visits := []wire.Session{
		journeys.Buying(persona.Sofia, wire.WithTimestamp(earlier)),
		journeys.Browsing(persona.Kate, wire.WithTimestamp(later)),
	}
	feed(p, visits)
	p.Feed(affinity.Envelope{}, shop.AddToCart(persona.Kate.TopMatch(catalog.All())).AnyEvent())

	stamps := p.Distill(func(events []affinity.Infused) []time.Time {
		out := make([]time.Time, 0, len(events))
		for _, e := range events {
			out = append(out, e.Infusion.At)
		}

		return out
	})

	var want []time.Time

	for _, session := range visits {
		for _, hit := range session {
			if affinity.Choices(affinity.Envelope{}, hit.Events[0]) {
				want = append(want, time.UnixMicro(hit.TimestampMicros).UTC())
			}
		}
	}

	want = append(want, time.Time{})

	assert.Equal(t, want, stamps)
	assert.True(t, stamps[0].After(earlier), "a visit's first choice is sent after its landing page, not with it")
	assert.True(t, slices.IsSortedFunc(stamps[:len(stamps)-1], func(a, b time.Time) int { return a.Compare(b) }), "events follow each other in time")
}

// TestDecayHalvesAtHalfLife pins the curve itself on a single purchase: full weight now,
// half after one half-life, a quarter after two — and no boost for an event from after
// now.
func TestDecayHalvesAtHalfLife(t *testing.T) {
	t.Parallel()

	pick := persona.Kate.TopMatch(catalog.All())
	cart := shop.AddToCart(pick).AnyEvent()

	for name, tt := range map[string]struct {
		age  time.Duration
		want personalization.Value
	}{
		"now":            {age: 0, want: 1},
		"one half-life":  {age: week, want: 0.5},
		"two half-lives": {age: 2 * week, want: 0.25},
		"from after now": {age: -week, want: 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			p := affinity.New(nil)
			p.Feed(affinity.Envelope{TimestampMicros: wire.BaseTime.Add(-tt.age).UnixMicro()}, cart)

			full := p.Distill(affinity.Flat)
			got := p.Distill(affinity.Decayed(wire.BaseTime, week))

			require.NotEmpty(t, full)
			for dimension, v := range full {
				assert.InDelta(t, float64(v*tt.want), float64(got[dimension]), 1e-6, dimension)
			}
		})
	}
}

// eventsOf is every event of a history, in order.
func eventsOf(history []wire.Session) []sesamy.Event[any] {
	var out []sesamy.Event[any]
	for _, session := range history {
		out = append(out, session.Events()...)
	}

	return out
}

// TestMonthRecoversPersona is TestAffinityRecoversPersona over a month of visits rather
// than a single session, distilled with decay: a steady taste must still come out as
// itself, and read per category as in TestAffinityNearestItemIsPurchase.
func TestMonthRecoversPersona(t *testing.T) {
	t.Parallel()

	for _, who := range persona.All() {
		t.Run(who.Name, func(t *testing.T) {
			t.Parallel()

			history := journeys.History(journeys.Month(who))
			p := affinity.New(nil)
			feed(p, history)

			got := p.Distill(affinity.Decayed(wire.BaseTime, week))
			assert.Equal(t, who.Name, nearestPersona(got).Name)
			assertPerCategory(t, got, who, eventsOf(history))
		})
	}
}

// TestDecayFollowsRecentTaste is what decay is for. A shopper spends the first half of
// the month on one persona's taste and the second half on another's; with a one-week
// half-life the affinity must follow whichever came last — for every ordered pair, so
// it is recency deciding and not which of the two tastes happens to be louder.
func TestDecayFollowsRecentTaste(t *testing.T) {
	t.Parallel()

	for _, old := range persona.All() {
		for _, recent := range persona.All() {
			if old.Name == recent.Name {
				continue
			}

			t.Run(old.Name+" then "+recent.Name, func(t *testing.T) {
				t.Parallel()

				history := drifted(old, recent)
				p := affinity.New(nil)
				feed(p, history)

				got := p.Distill(affinity.Decayed(wire.BaseTime, week))
				assert.Equal(t, recent.Name, nearestPersona(got).Name)
				assertPerCategory(t, got, recent, eventsOf(history[3:])) // the recent half
			})
		}
	}
}

// TestUndecayedMisreadsDrift is the other side of TestDecayFollowsRecentTaste: summed
// flat, the same months are misread. Sofia's dresses carry the largest attractors, so
// her half of a month outweighs Kate's; and Mira's three visits outweigh Lena's four, so
// a shopper who has moved on still reads as who they were.
//
// Flat sums used to have a third failure: Lena then Kate read as Mira, an average of two
// tastes that was neither. That came from category listings outweighing choices, and went
// once category listings stopped counting (see choices); across all twelve drifts, a flat
// sum now reads one of the two real tastes, just too often the old one — four times in
// twelve.
func TestUndecayedMisreadsDrift(t *testing.T) {
	t.Parallel()

	for name, tt := range map[string]struct {
		old, recent, flat persona.Persona
	}{
		"louder old taste wins": {old: persona.Sofia, recent: persona.Kate, flat: persona.Sofia},
		"old taste lingers":     {old: persona.Mira, recent: persona.Lena, flat: persona.Mira},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			p := affinity.New(nil)
			feed(p, drifted(tt.old, tt.recent))

			assert.Equal(t, tt.flat.Name, nearestPersona(p.Distill(affinity.Flat)).Name)
		})
	}
}

// TestDecayIsRepeatable keeps decay a pure read: the same now gives a bit-identical
// state, and moving now forward only ever fades the still, never rewrites it.
func TestDecayIsRepeatable(t *testing.T) {
	t.Parallel()

	visit := journeys.Buying(persona.Kate, wire.WithTimestamp(wire.BaseTime))
	end := time.UnixMicro(visit[len(visit)-1].TimestampMicros).UTC() // every event is in the past

	p := affinity.New(nil)
	add(p, visit)

	now := p.Distill(affinity.Decayed(end, week))
	for range 4 {
		assert.Equal(t, now, p.Distill(affinity.Decayed(end, week)))
	}

	later := p.Distill(affinity.Decayed(end.Add(week), week))
	for dimension, v := range now {
		assert.InDelta(t, float64(v/2), float64(later[dimension]), 1e-6, dimension)
	}

	assert.Equal(t, now, p.Distill(affinity.Decayed(end, week)), "distilling later modified the still")
}

// TestFeedWithoutTimeDecaysAway pins what Feed documents: an event with no recording time
// is infinitely old to a time-aware recipe, and contributes nothing once decayed.
func TestFeedWithoutTimeDecaysAway(t *testing.T) {
	t.Parallel()

	p := affinity.New(nil)
	p.Feed(affinity.Envelope{}, kateJourney()...)

	require.NotEmpty(t, p.Distill(affinity.Flat))
	for dimension, v := range p.Distill(affinity.Decayed(wire.BaseTime, week)) {
		assert.Zero(t, v, dimension)
	}
}

// TestStampReadsEnvelopeSession pins where the session comes from: the envelope, not
// the event. Every event of a visit carries that visit's session id, and an
// event added with a zero envelope carries none.
func TestStampReadsEnvelopeSession(t *testing.T) {
	t.Parallel()

	history := journeys.History(journeys.Month(persona.Kate))

	p := affinity.New(nil)
	feed(p, history)

	want := make([]string, 0, len(history))
	for _, session := range history {
		want = append(want, session.ID())
	}

	got := p.Distill(func(events []affinity.Infused) []string {
		var out []string
		for _, v := range visits.Of(events) {
			out = append(out, v.Session)
		}

		return out
	})
	assert.Equal(t, want, got)

	bare := affinity.New(nil)
	bare.Feed(affinity.Envelope{}, kateJourney()...)
	assert.Equal(t, []string{""}, bare.Distill(func(events []affinity.Infused) []string {
		return []string{visits.Of(events)[0].Session}
	}))
}

// consented keeps only events from batches whose shopper consented to personalization.
// It is a cut by where an event came from rather than by what it is, which only the
// envelope can answer.
func consented(env affinity.Envelope, _ sesamy.Event[any]) bool {
	return env.Personalization()
}

// TestCutSeesEnvelope is why the cut gets the envelope too. Sofia shops twice
// without consent in the middle of Kate's month; a personalization still must never
// see those visits, so the month reads as Kate's in one unbroken phase — where, kept,
// the same visits would split it.
func TestCutSeesEnvelope(t *testing.T) {
	t.Parallel()

	visitsOf := journeys.Month(persona.Kate)
	visitsOf[2].Persona = persona.Sofia
	visitsOf[3].Persona = persona.Sofia

	history := journeys.History(visitsOf)
	for _, i := range []int{2, 3} {
		history[i] = history[i].WithConsent(wire.ConsentDenied())
	}

	all, consentCut := affinity.New(nil), affinity.New(consented)
	feed(all, history)
	feed(consentCut, history)

	kept := 0
	for i, session := range history {
		if i != 2 && i != 3 {
			kept += len(choicesIn(session.Events()))
		}
	}

	assert.Equal(t, kept, consentCut.Len())
	assert.Equal(t, []string{"Kate", "Sofia", "Kate"}, phaseNames(all.Distill(affinity.Phases(affinity.DefaultPhaseThreshold))))
	assert.Equal(t, []string{"Kate"}, phaseNames(consentCut.Distill(affinity.Phases(affinity.DefaultPhaseThreshold))))
}

// feed feeds a shopper's visits into a still, request by request.
func feed(c *affinity.Still, history []wire.Session) {
	for _, session := range history {
		add(c, session)
	}
}
