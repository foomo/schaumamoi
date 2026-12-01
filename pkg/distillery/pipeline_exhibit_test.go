package distillery_test

import (
	"cmp"
	"fmt"
	"reflect"
	"runtime"
	"slices"
	"strings"

	"github.com/foomo/schaumamoi/pkg/distillery/stills/affinity"
	"github.com/foomo/schaumamoi/pkg/distillery/stills/popularity"
	"github.com/foomo/schaumamoi/pkg/internal/mock/catalog"
	"github.com/foomo/schaumamoi/pkg/internal/mock/journeys"
	"github.com/foomo/schaumamoi/pkg/internal/mock/persona"
	"github.com/foomo/schaumamoi/pkg/internal/mock/shop"
	"github.com/foomo/schaumamoi/pkg/internal/mock/wire"
	"github.com/foomo/schaumamoi/pkg/personalization"
	"github.com/foomo/sesamy-go/pkg/sesamy"
)

// The pipeline section of the distillery exhibit: how a still works, step by step, shown
// with two stills side by side — the affinity still and the popularity still — fed the
// same visit. Their infuser chains are read off the code and the trace is run through
// them, so both stay true to it; only the one-line docs are written here, and an infuser
// without one fails the exhibit.

// stage is one named step of a still with a line saying what it does.
type stage struct {
	Name, Doc string
}

// infuserDocs says what each infuser contributes, per still.
var infuserDocs = map[string]map[string]string{
	"affinity": {
		"Stamp":         "copies the batch's time and session off the envelope, so a recipe can decay by age and group by visit",
		"AddAttractors": "sums the attractors of the event's items into one taste vector, whatever their category",
		"WeighByIntent": "scales that by how deliberate the choice is: select and view 1, the cart 3",
	},
	"popularity": {
		"Stamp": "copies the batch's time, and nothing else of the envelope: no session, no shopper",
		"Weigh": "takes the ids of the event's items, and the weight of its kind: select 1, view 2, the cart 5",
	},
}

// side is one still of the comparison: what it is fed, how it is set up, and what it makes.
type side struct {
	Name, Key, Package string
	Fed                string
	Cut                string
	Infusers           []stage
	Infusion           string
	DrawOff            string
	Recipes            []stage
}

// traceCell is what one still did with one event: kept or cut, and what each infuser made.
type traceCell struct {
	Kept  bool
	Steps []string
}

// traceRow is one event of the traced visit, through both stills.
type traceRow struct {
	N          int
	Event      string
	Subject    string
	Items      int
	Affinity   traceCell
	Popularity traceCell
}

// ranked is a product with its popularity score, for its picture.
type ranked struct {
	Item  catalog.Item
	Score float64
}

// tasteReading is what an affinity still distilled: the vector, and who it reads as.
type tasteReading struct {
	Vector personalization.Vector
	Reads  persona.Persona
}

// pipelineSection is the data behind the section.
type pipelineSection struct {
	Affinity, Popularity side
	Batch                string
	Envelope             affinity.Envelope
	Trace                []traceRow

	// what each still distills from the traced visit alone, and from a month of traffic
	VisitTaste       tasteReading
	VisitPopular     []ranked
	MonthTaste       tasteReading
	MonthPopular     []ranked
	MonthChoices     int
	MonthShopChoices int
}

// funcName is a function's own name, without its package or receiver — how the exhibit
// labels an infuser it read off a chain. A method value's name ends in -fm.
func funcName(fn any) string {
	name := runtime.FuncForPC(reflect.ValueOf(fn).Pointer()).Name()

	return strings.TrimSuffix(name[strings.LastIndex(name, ".")+1:], "-fm")
}

// chain names a still's infusers off the code, each with its doc.
func chain[I any](still string, infusers []I) ([]stage, error) {
	out := make([]stage, 0, len(infusers))

	for _, infuse := range infusers {
		name := funcName(infuse)

		doc, ok := infuserDocs[still][name]
		if !ok {
			return nil, fmt.Errorf("%s infuser %s has no doc in infuserDocs", still, name)
		}

		out = append(out, stage{Name: name, Doc: doc})
	}

	return out, nil
}

// pipeline builds the section: both stills' setup off the code, the visit traced through
// both request by request, and what each distills from it and from a month.
func pipeline(label string, session wire.Session) (pipelineSection, error) {
	pop := popularity.DefaultPopularity
	popInfusers := []func(popularity.Envelope, sesamy.Event[any], popularity.Infusion) popularity.Infusion{popularity.Stamp, pop.Weigh}

	s := pipelineSection{Batch: label, Envelope: affinity.Envelope(session[0])}

	affInfusers, err := chain("affinity", affinityInfusers)
	if err != nil {
		return s, err
	}

	popStages, err := chain("popularity", popInfusers)
	if err != nil {
		return s, err
	}

	s.Affinity = side{
		Name: "Affinity still", Key: "affinity", Package: "stills/affinity",
		Fed:      "one shopper's events: there is one affinity still per shopper",
		Cut:      "keeps selections, views and carts (Choices); a consent cut can narrow it further, since the cut sees the envelope",
		Infusers: affInfusers,
		Infusion: "At · Session · Affinity: when, in which visit, and the taste the choice carries",
		DrawOff:  fmt.Sprintf("by count: keeps the newest %d choices; on request, e.g. InSession(id) to forget a visit", affinity.DefaultKeep),
		Recipes: []stage{
			{"Fade.Vector", "the personalization vector the shop ranks every category with: faded per choice, collapsing its past on a strong change of intent"},
			{"Decayed", "the taste, every choice halved per half-life of age"},
			{"Phases", "the history cut into phases of steady taste, a visit at a time"},
		},
	}

	s.Popularity = side{
		Name: "Popularity still", Key: "popularity", Package: "stills/popularity",
		Fed:      "every shopper's events: there is one popularity still for the shop",
		Cut:      "keeps the choices Weights names (selections, views and carts) — the same events, for a different reason",
		Infusers: popStages,
		Infusion: "At · Items · Weight: when, which products, and how much it counts — no session, no taste",
		DrawOff:  fmt.Sprintf("by time: after every feed, choices older than %d days, from the batch fed", int(pop.Window.Hours()/24)),
		Recipes: []stage{
			{"Scores", fmt.Sprintf("each product's weights summed, every choice halved per half-life of %d days", int(pop.HalfLife.Hours()/24))},
			{"Ranking", "the products by that score, most popular first"},
		},
	}

	affStill, popStill := newAffinityStill(nil), pop.New()

	for n, hit := range session {
		env, e := affinity.Envelope(hit), hit.Events[0]

		var p shop.ItemListParams // every event here carries its items under "items"
		_ = e.DecodeParams(&p)

		row := traceRow{N: n + 1, Event: string(e.Name), Items: len(p.Items)}

		switch {
		case p.ItemListID != "" && len(p.Items) != 1:
			row.Subject = p.ItemListID
		case len(p.Items) == 1:
			row.Subject = p.Items[0].ItemName
		}

		// what each still makes of the event, infuser by infuser; a cut event never
		// reaches its infusers
		if row.Affinity.Kept = choices(env, e); row.Affinity.Kept {
			var d infusion
			for _, infuse := range affinityInfusers {
				before := d
				d = infuse(env, e, d)
				row.Affinity.Steps = append(row.Affinity.Steps, summarize(funcName(infuse), e, before, d))
			}
		}

		penv := popularity.Envelope(hit)
		if row.Popularity.Kept = pop.Choices(penv, e); row.Popularity.Kept {
			var d popularity.Infusion
			for _, infuse := range popInfusers {
				d = infuse(penv, e, d)
				row.Popularity.Steps = append(row.Popularity.Steps, summarizePopularity(funcName(infuse), d))
			}
		}

		s.Trace = append(s.Trace, row)

		affStill.Feed(env, hit.Events...)
		popStill.Feed(penv, hit.Events...)
	}

	now := wire.BaseTime
	s.VisitTaste = readTaste(affStill.Distill(affinity.DefaultFade.Vector))
	s.VisitPopular = top(popStill.Distill(pop.Ranking(now)), 6)

	// a month: Kate's in her own still, everybody's in the shop's one
	kate := newAffinityStill(nil)
	shopStill := pop.New()

	for _, who := range persona.All() {
		for _, visit := range journeys.History(journeys.Month(who), wire.WithClientID("C-"+strings.ToUpper(who.Name))) {
			for _, hit := range visit {
				if who.Name == persona.Kate.Name {
					kate.Feed(affinity.Envelope(hit), hit.Events...)
				}

				shopStill.Feed(popularity.Envelope(hit), hit.Events...)
			}
		}
	}

	s.MonthTaste = readTaste(kate.Distill(affinity.DefaultFade.Vector))
	s.MonthPopular = top(shopStill.Distill(pop.Ranking(now)), 6)
	s.MonthChoices, s.MonthShopChoices = kate.Len(), shopStill.Len()

	return s, nil
}

// readTaste is a distilled vector and the persona it is nearest to.
func readTaste(v personalization.Vector) tasteReading {
	return tasteReading{Vector: v, Reads: nearestPersona(v, persona.All())}
}

// top is the first n of a popularity ranking, with the products for their pictures.
func top(ranking []popularity.Ranked, n int) []ranked {
	byID := map[string]catalog.Item{}
	for _, item := range catalog.All() {
		byID[item.ItemID] = item
	}

	out := make([]ranked, 0, n)
	for _, r := range ranking[:min(n, len(ranking))] {
		out = append(out, ranked{Item: byID[r.ItemID], Score: r.Score})
	}

	return out
}

// summarize says what one affinity infuser changed, in the terms of that infuser.
func summarize(name string, e testEvent, before, after infusion) string {
	switch name {
	case "Stamp":
		return after.At.UTC().Format("Mon 2 Jan 15:04") + " · " + after.Session
	case "AddAttractors":
		return fmt.Sprintf("%d dimensions · %s", len(after.Affinity), strongest(after.Affinity, 2))
	case "WeighByIntent":
		w := intentWeight[e.Name]
		if w == 0 {
			return "× 0 — offered, not chosen"
		}

		return fmt.Sprintf("× %.3g → %s", float64(w), strongest(after.Affinity, 3))
	default:
		return fmt.Sprintf("%+v", after)
	}
}

// summarizePopularity says what one popularity infuser made of the event.
func summarizePopularity(name string, after popularity.Infusion) string {
	switch name {
	case "Stamp":
		return after.At.UTC().Format("Mon 2 Jan 15:04") + " · no session"
	case "Weigh":
		return fmt.Sprintf("× %.3g · %s", after.Weight, strings.Join(after.Items, ", "))
	default:
		return fmt.Sprintf("%+v", after)
	}
}

// strongest lists the n largest dimensions of a vector.
func strongest(m personalization.Vector, n int) string {
	dims := make([]personalization.Dimension, 0, len(m))
	for d := range m {
		dims = append(dims, d)
	}

	slices.SortFunc(dims, func(a, b personalization.Dimension) int {
		if c := cmp.Compare(m[b], m[a]); c != 0 {
			return c
		}

		return cmp.Compare(a, b)
	})

	parts := make([]string, 0, n)
	for _, d := range dims[:min(n, len(dims))] {
		parts = append(parts, fmt.Sprintf("%s %.3g", d, float64(m[d])))
	}

	return strings.Join(parts, ", ")
}
