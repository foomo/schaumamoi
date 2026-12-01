// Package popularity is the still that tells how popular each product is: how often it
// is chosen, weighed by how deliberate the choice was, and faded by age.
//
// Where the affinity still keeps one shopper's choices to learn their taste, a popularity
// still is fed everybody's: every selection, view and add to cart, whoever made it and in
// whichever session. It keeps no session and no taste — only when a choice was made, which
// products it was about, and how much it counts:
//
//   - Cut: it keeps the events that have a weight (Weights) and cuts everything else,
//     category listings included: what the shop offered says nothing of what is popular.
//   - Infuse: each kept event gets its time (Stamp) and the ids of its items with the
//     event's weight (Weigh).
//   - Draw off: what is older than Window is drawn off after every feed, against the time
//     of the batch fed: popularity is about now, and the still stays bounded.
//   - Distill: Scores sums each product's weights, faded by age with a half-life;
//     Ranking orders the products by it.
//
// Every number is configurable: a Popularity is a value, like affinity.Fade, and
// DefaultPopularity is the one the test shop uses.
package popularity

import (
	"cmp"
	"encoding/json"
	"math"
	"slices"
	"time"

	"github.com/foomo/schaumamoi/pkg/distillery"
	"github.com/foomo/sesamy-go/pkg/encoding/mpv2"
	"github.com/foomo/sesamy-go/pkg/sesamy"
)

type (
	// Envelope is the Measurement Protocol envelope a batch arrived in, as sesamy-go
	// decodes it: a payload off the stream converts for free, popularity.Envelope(payload).
	Envelope mpv2.Payload[any]

	// Infusion is what the still keeps of a choice: when it was made, which products it
	// was about, and how much it counts. No session, no shopper, no taste.
	Infusion struct {
		At     time.Time
		Items  []string
		Weight float64
	}

	Still         = distillery.Still[Envelope, any, Infusion]
	Infused       = distillery.Infused[any, Infusion]
	Rule          = distillery.Rule[any, Infusion]
	Recipe[S any] = distillery.Recipe[any, Infusion, S]

	// Popularity is how a popularity still weighs, fades and forgets:
	//
	//   - Weights is how much each kind of choice counts; events without a weight are cut.
	//   - HalfLife is how fast a choice fades: after one half-life it counts half. Zero
	//     means no fading, every choice in the window counts in full.
	//   - Window is how long a choice is kept at all: older ones are drawn off after every
	//     feed. Zero keeps everything.
	Popularity struct {
		Weights  map[sesamy.EventName]float64
		HalfLife time.Duration
		Window   time.Duration
	}

	// Ranked is one product's place in a ranking: its item id and its score.
	Ranked struct {
		ItemID string
		Score  float64
	}
)

// DefaultPopularity counts an add to cart five times a selection and a view twice: the
// closer to buying, the more a choice says. A choice counts half after a week, and is
// forgotten after four.
var DefaultPopularity = Popularity{
	Weights: map[sesamy.EventName]float64{
		sesamy.EventNameSelectItem: 1,
		sesamy.EventNameViewItem:   2,
		sesamy.EventNameAddToCart:  5,
	},
	HalfLife: 7 * 24 * time.Hour,
	Window:   28 * 24 * time.Hour,
}

// At is when the batch was recorded: its timestamp_micros, or the zero time if it has none.
func (e Envelope) At() time.Time {
	if e.TimestampMicros == 0 {
		return time.Time{}
	}

	return time.UnixMicro(e.TimestampMicros).UTC()
}

// Rules builds the draw-off rules for a popularity still.
var Rules distillery.Rules[any, Infusion]

// New is a popularity still set up as p says: it keeps the choices p weighs, infuses their
// time, items and weight, and draws off what is older than p.Window.
func (p Popularity) New() *Still {
	config := distillery.Config[Envelope, any, Infusion]{
		Cut:      p.Choices,
		Infusers: []distillery.Infuser[Envelope, any, Infusion]{Stamp, p.Weigh},
	}

	if p.Window > 0 {
		config.DrawOff = func(env Envelope) Rule { return p.OlderThan(env.At()) }
	}

	return distillery.New(config)
}

// Choices is the cut: it keeps the events p weighs, and nothing else.
func (p Popularity) Choices(_ Envelope, e sesamy.Event[any]) bool {
	_, ok := p.Weights[e.Name]

	return ok
}

// Stamp copies the batch's time onto the choice. The session is not kept: popularity does
// not care in which visit a choice was made.
func Stamp(env Envelope, _ sesamy.Event[any], i Infusion) Infusion {
	i.At = env.At()

	return i
}

// items is what a choice says about products: the ids of its items.
type items struct {
	Items []struct {
		ItemID string `json:"item_id"`
	} `json:"items"`
}

// Weigh infuses the ids of the event's items and the weight p gives its kind. An event
// whose items do not decode keeps its weight and counts for no product.
//
// The params are read through JSON rather than sesamy.Event.DecodeParams: decoded off the
// wire they are a plain map either way, but in memory an item type that embeds params.Item
// untagged (catalog.Item does) only shows its item_id once marshalled, since mapstructure
// does not inline an untagged embedded field.
func (p Popularity) Weigh(_ Envelope, e sesamy.Event[any], i Infusion) Infusion {
	i.Weight = p.Weights[e.Name]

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

// OlderThan draws off the choices made more than p.Window before now. A choice without a
// time counts as infinitely old.
func (p Popularity) OlderThan(now time.Time) Rule {
	cutoff := now.Add(-p.Window)

	return Rules.Where(func(e Infused) bool {
		return e.Infusion.At.IsZero() || e.Infusion.At.Before(cutoff)
	})
}

// Scores is the recipe that sums each product's weights, every choice faded by its age
// at now with p.HalfLife. Now is handed in, not read off the clock, so distilling stays a
// pure read. A choice from after now counts in full.
func (p Popularity) Scores(now time.Time) Recipe[map[string]float64] {
	return func(events []Infused) map[string]float64 {
		out := map[string]float64{}

		for _, e := range events {
			w := e.Infusion.Weight * p.fade(now.Sub(e.Infusion.At))
			for _, id := range e.Infusion.Items {
				out[id] += w
			}
		}

		return out
	}
}

// Ranking is the recipe that orders the products by Scores, most popular first, ties by
// item id so the order is stable.
func (p Popularity) Ranking(now time.Time) Recipe[[]Ranked] {
	scores := p.Scores(now)

	return func(events []Infused) []Ranked {
		s := scores(events)

		out := make([]Ranked, 0, len(s))
		for id, score := range s {
			out = append(out, Ranked{ItemID: id, Score: score})
		}

		slices.SortFunc(out, func(a, b Ranked) int {
			if c := cmp.Compare(b.Score, a.Score); c != 0 {
				return c
			}

			return cmp.Compare(a.ItemID, b.ItemID)
		})

		return out
	}
}

// fade is how much a choice of the given age counts: 1 now, half after one half-life.
func (p Popularity) fade(age time.Duration) float64 {
	if p.HalfLife <= 0 || age <= 0 {
		return 1
	}

	return math.Exp2(-float64(age) / float64(p.HalfLife))
}
