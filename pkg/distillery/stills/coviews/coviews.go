// Package coviews is the still that tells which products are viewed together: in how many
// visits, across all shoppers, two products were both viewed.
//
// Like the popularity still it is fed everybody's traffic, and there is one for the shop.
// Unlike it, the visit is all that matters: two views count together only if the same
// shopper made them in the same session, however far apart, and a product viewed twice in
// one visit counts once.
//
//   - Cut: it keeps the views (Events, view_item by default) and cuts everything else.
//   - Infuse: each kept view gets its time and its visit (Stamp), and the ids of its items
//     (Items).
//   - Draw off: what is older than Window is drawn off after every feed, against the time
//     of the batch fed, so the still stays bounded and the pairs current.
//   - Distill: Pairs counts, for every two products, the visits that viewed both, most
//     frequent first; With does the same for the products viewed with one product.
//
// A visit is the shopper's client id and their session id together: GA4 numbers sessions
// per client, so two shoppers' sessions can share an id, and their views are not together.
package coviews

import (
	"cmp"
	"encoding/json"
	"slices"
	"time"

	"github.com/foomo/schaumamoi/pkg/distillery"
	"github.com/foomo/sesamy-go/pkg/encoding/mpv2"
	"github.com/foomo/sesamy-go/pkg/sesamy"
)

type (
	// Envelope is the Measurement Protocol envelope a batch arrived in, as sesamy-go
	// decodes it: a payload off the stream converts for free, coviews.Envelope(payload).
	Envelope mpv2.Payload[any]

	// Infusion is what the still keeps of a view: when it was made, in which visit, and
	// which products it was about.
	Infusion struct {
		At    time.Time
		Visit string
		Items []string
	}

	Still         = distillery.Still[Envelope, any, Infusion]
	Infused       = distillery.Infused[any, Infusion]
	Rule          = distillery.Rule[any, Infusion]
	Recipe[S any] = distillery.Recipe[any, Infusion, S]

	// Coviews is which events a coviews still counts and how long it keeps them:
	//
	//   - Events are the kinds of event that count as a view; everything else is cut.
	//   - Window is how long a view is kept at all: older ones are drawn off after every
	//     feed. Zero keeps everything.
	Coviews struct {
		Events []sesamy.EventName
		Window time.Duration
	}

	// Pair is two products, A before B by item id, and the number of visits that viewed both.
	Pair struct {
		A, B   string
		Visits int
	}

	// Partner is a product viewed with another, and the number of visits that viewed both.
	Partner struct {
		ItemID string
		Visits int
	}
)

// DefaultCoviews counts item views, and forgets them after four weeks.
var DefaultCoviews = Coviews{
	Events: []sesamy.EventName{sesamy.EventNameViewItem},
	Window: 28 * 24 * time.Hour,
}

// At is when the batch was recorded: its timestamp_micros, or the zero time if it has none.
func (e Envelope) At() time.Time {
	if e.TimestampMicros == 0 {
		return time.Time{}
	}

	return time.UnixMicro(e.TimestampMicros).UTC()
}

// Visit is the visit the batch belongs to: the client id and the session id together, or
// empty if the envelope has no session.
func (e Envelope) Visit() string {
	if e.SessionID == "" {
		return ""
	}

	return e.ClientID + "/" + e.SessionID
}

// Rules builds the draw-off rules for a coviews still.
var Rules distillery.Rules[any, Infusion]

// New is a coviews still set up as c says: it keeps the views c counts, infuses their
// time, visit and items, and draws off what is older than c.Window.
func (c Coviews) New() *Still {
	config := distillery.Config[Envelope, any, Infusion]{
		Cut:      c.Views,
		Infusers: []distillery.Infuser[Envelope, any, Infusion]{Stamp, Items},
	}

	if c.Window > 0 {
		config.DrawOff = func(env Envelope) Rule { return c.OlderThan(env.At()) }
	}

	return distillery.New(config)
}

// Views is the cut: it keeps the events c counts as views, and nothing else.
func (c Coviews) Views(_ Envelope, e sesamy.Event[any]) bool {
	return slices.Contains(c.Events, e.Name)
}

// Stamp copies the batch's time and visit onto the view.
func Stamp(env Envelope, _ sesamy.Event[any], i Infusion) Infusion {
	i.At, i.Visit = env.At(), env.Visit()

	return i
}

// items is what a view says about products: the ids of its items.
type items struct {
	Items []struct {
		ItemID string `json:"item_id"`
	} `json:"items"`
}

// Items infuses the ids of the event's items. Like popularity.Weigh it reads the params
// through JSON, so in-memory items that embed params.Item untagged show their item_id too.
func Items(_ Envelope, e sesamy.Event[any], i Infusion) Infusion {
	var params items

	raw, err := json.Marshal(e.Params)
	if err != nil || json.Unmarshal(raw, &params) != nil {
		return i
	}

	i.Items = make([]string, 0, len(params.Items))
	for _, item := range params.Items {
		if item.ItemID != "" {
			i.Items = append(i.Items, item.ItemID)
		}
	}

	return i
}

// OlderThan draws off the views made more than c.Window before now. A view without a time
// counts as infinitely old.
func (c Coviews) OlderThan(now time.Time) Rule {
	cutoff := now.Add(-c.Window)

	return Rules.Where(func(e Infused) bool {
		return e.Infusion.At.IsZero() || e.Infusion.At.Before(cutoff)
	})
}

// Pairs is the recipe that counts, for every two products viewed in the same visit, the
// visits that viewed both: most frequent first, ties by item ids so the order is stable.
func Pairs() Recipe[[]Pair] {
	return func(events []Infused) []Pair {
		counts := map[[2]string]int{}

		for _, viewed := range visits(events) {
			for i, a := range viewed {
				for _, b := range viewed[i+1:] {
					counts[[2]string{a, b}]++
				}
			}
		}

		out := make([]Pair, 0, len(counts))
		for p, n := range counts {
			out = append(out, Pair{A: p[0], B: p[1], Visits: n})
		}

		slices.SortFunc(out, func(x, y Pair) int {
			return cmp.Or(cmp.Compare(y.Visits, x.Visits), cmp.Compare(x.A, y.A), cmp.Compare(x.B, y.B))
		})

		return out
	}
}

// With is the recipe that counts, for every product viewed in a visit with itemID, the
// visits that viewed both: "viewed together with", most frequent first, ties by item id.
func With(itemID string) Recipe[[]Partner] {
	return func(events []Infused) []Partner {
		counts := map[string]int{}

		for _, viewed := range visits(events) {
			if _, ok := slices.BinarySearch(viewed, itemID); !ok {
				continue
			}

			for _, id := range viewed {
				if id != itemID {
					counts[id]++
				}
			}
		}

		out := make([]Partner, 0, len(counts))
		for id, n := range counts {
			out = append(out, Partner{ItemID: id, Visits: n})
		}

		slices.SortFunc(out, func(x, y Partner) int {
			return cmp.Or(cmp.Compare(y.Visits, x.Visits), cmp.Compare(x.ItemID, y.ItemID))
		})

		return out
	}
}

// visits is the products viewed in each visit, each product once, sorted by item id. Views
// without a visit belong to none: there is nothing to tell what they were viewed with.
func visits(events []Infused) map[string][]string {
	seen := map[string]map[string]bool{}

	for _, e := range events {
		if e.Infusion.Visit == "" {
			continue
		}

		if seen[e.Infusion.Visit] == nil {
			seen[e.Infusion.Visit] = map[string]bool{}
		}

		for _, id := range e.Infusion.Items {
			seen[e.Infusion.Visit][id] = true
		}
	}

	out := make(map[string][]string, len(seen))
	for visit, ids := range seen {
		sorted := make([]string, 0, len(ids))
		for id := range ids {
			sorted = append(sorted, id)
		}

		slices.Sort(sorted)
		out[visit] = sorted
	}

	return out
}
