package distillery_test

import (
	"slices"
	"testing"
	"time"

	"github.com/foomo/schaumamoi/pkg/internal/mock/catalog"
	"github.com/foomo/schaumamoi/pkg/internal/mock/journeys"
	"github.com/foomo/schaumamoi/pkg/internal/mock/persona"
	"github.com/foomo/schaumamoi/pkg/internal/mock/shop"
	"github.com/foomo/schaumamoi/pkg/internal/mock/wire"
	"github.com/foomo/schaumamoi/pkg/personalization"
	"github.com/foomo/sesamy-go/pkg/encoding/mpv2"
	"github.com/foomo/sesamy-go/pkg/sesamy"
	"github.com/stretchr/testify/require"
)

// What the distillery exhibit needs to read the affinity still. The readings and their
// tests live in pkg/distillery/stills/affinity; these go with the exhibit's move there.

// itemsParams is the one thing every ecommerce event has in common. Decoding into
// catalog.Item keeps the attractor and, in memory, the category — see TestItemDecode for why
// the GA4 fields come back zeroed off the wire.
type itemsParams struct {
	Items []catalog.Item `json:"items"`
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
func touchedCategories(t *testing.T, events []testEvent) []string {
	t.Helper()

	var out []string

	for _, e := range events {
		if _, ok := intentWeight[e.Name]; !ok {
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

// addPayload is how a routed batch reaches the still: its events, with the envelope
// fields that differ between batches resolved into an envelope.
func addPayload(p *testStill, payload mpv2.Payload[any]) {
	p.Feed(envelopeOf(payload), payload.Events...)
}

// addSession feeds a visit into the still as the client sent it: request by request, each
// with its own envelope.
func addSession(p *testStill, session wire.Session) {
	for _, hit := range session {
		addPayload(p, hit)
	}
}

// envelopeOf resolves the fields of an mpv2 envelope that differ between batches.
func envelopeOf(payload mpv2.Payload[any]) envelope {
	return envelope(payload)
}

// purchased is the item the journey put in the cart.
func purchased(t *testing.T, events []testEvent) catalog.Item {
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

const week = 7 * 24 * time.Hour

// eventsOf is every event of a history, in order.
func eventsOf(history []wire.Session) []testEvent {
	var out []testEvent
	for _, session := range history {
		out = append(out, session.Events()...)
	}

	return out
}

// addHistory feeds a shopper's visits into the still, request by request.
func addHistory(p *testStill, history []wire.Session) {
	for _, session := range history {
		addSession(p, session)
	}
}

// drifted is a month that starts with one taste and settles on another: the first three
// visits, up to two weeks ago and including the first purchase, are old's; the rest,
// ending with today's purchase, are recent's.
func drifted(old, recent persona.Persona) []wire.Session {
	visits := journeys.Month(recent)
	for i := range 3 {
		visits[i].Persona = old
	}

	return journeys.History(visits)
}

// consented keeps only events from batches whose shopper consented to personalization.
// It is a cut by where an event came from rather than by what it is, which only the
// envelope can answer.
func consented(env envelope, _ testEvent) bool {
	return env.Personalization()
}
