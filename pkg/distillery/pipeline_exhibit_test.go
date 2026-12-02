package distillery_test

import (
	"cmp"
	"fmt"
	"reflect"
	"runtime"
	"slices"
	"strings"

	"github.com/foomo/schaumamoi/pkg/distillery/stills/affinity"
	"github.com/foomo/schaumamoi/pkg/internal/mock/journeys"
	"github.com/foomo/schaumamoi/pkg/internal/mock/persona"
	"github.com/foomo/schaumamoi/pkg/internal/mock/shop"
	"github.com/foomo/schaumamoi/pkg/internal/mock/wire"
	"github.com/foomo/schaumamoi/pkg/personalization"
)

// The pipeline section of the distillery exhibit: how a still works, step by step, with the
// affinity still as the example. Its infuser chain is read off the code and the trace is
// run through it, so both stay true to it; only the one-line docs are written here, and an
// infuser without one fails the exhibit.

// stage is one named step of the still with a line saying what it does.
type stage struct {
	Name, Doc string
}

// infuserDocs says what each infuser in the affinity chain contributes.
var infuserDocs = map[string]string{
	"Stamp":         "copies the batch's time and session off the envelope, so a recipe can decay by age and group by visit",
	"AddAttractors": "sums the attractors of the event's items into one taste vector, whatever their category",
	"WeighByIntent": "scales that by how deliberate the choice is: select and view 1, the cart 3",
}

// recipes are the affinity still's recipes, as the section lists them.
var recipes = []stage{
	{"Fade.Vector", "the personalization vector the shop ranks every category with: faded per choice, collapsing its past on a strong change of intent"},
	{"Decayed", "the taste, every choice halved per half-life of age"},
	{"Phases", "the history cut into phases of steady taste, a visit at a time"},
}

// traceRow is one event of the traced visit on its way through the still.
type traceRow struct {
	N       int
	Event   string
	Subject string
	Items   int
	Kept    bool
	Consent bool
	Steps   []string
}

// tasteReading is what the still distilled: the vector, and who it reads as.
type tasteReading struct {
	Vector personalization.Vector
	Reads  persona.Persona
}

// pipelineSection is the data behind the section.
type pipelineSection struct {
	Infusers []stage
	Recipes  []stage
	Keep     int
	Batch    string
	Envelope affinity.Envelope
	Trace    []traceRow

	// what the still distills from the traced visit alone, and from Kate's whole month
	VisitTaste   tasteReading
	VisitChoices int
	MonthTaste   tasteReading
	MonthChoices int
	MonthVisits  int
}

// funcName is a function's own name, without its package or receiver — how the exhibit
// labels an infuser it read off the chain. A method value's name ends in -fm.
func funcName(fn any) string {
	name := runtime.FuncForPC(reflect.ValueOf(fn).Pointer()).Name()

	return strings.TrimSuffix(name[strings.LastIndex(name, ".")+1:], "-fm")
}

// pipeline builds the section: the still's setup off the code, the visit traced through it
// request by request, and what the still distills from it and from Kate's month.
func pipeline(label string, session wire.Session) (pipelineSection, error) {
	s := pipelineSection{Recipes: recipes, Keep: affinity.DefaultKeep, Batch: label, Envelope: affinity.Envelope(session[0])}

	for _, infuse := range affinityInfusers {
		name := funcName(infuse)

		doc, ok := infuserDocs[name]
		if !ok {
			return s, fmt.Errorf("infuser %s has no doc in infuserDocs", name)
		}

		s.Infusers = append(s.Infusers, stage{Name: name, Doc: doc})
	}

	still := newAffinityStill(nil)

	for n, hit := range session {
		env, e := affinity.Envelope(hit), hit.Events[0]

		var p shop.ItemListParams // every event here carries its items under "items"
		_ = e.DecodeParams(&p)

		row := traceRow{N: n + 1, Event: string(e.Name), Items: len(p.Items), Kept: choices(env, e), Consent: consented(env, e)}

		switch {
		case p.ItemListID != "" && len(p.Items) != 1:
			row.Subject = p.ItemListID
		case len(p.Items) == 1:
			row.Subject = p.Items[0].ItemName
		}

		// what each infuser made of the event; a cut event never reaches them
		if row.Kept {
			var d infusion
			for _, infuse := range affinityInfusers {
				before := d
				d = infuse(env, e, d)
				row.Steps = append(row.Steps, summarize(funcName(infuse), e, before, d))
			}
		}

		s.Trace = append(s.Trace, row)

		still.Feed(env, hit.Events...)
	}

	s.VisitTaste = readTaste(still.Distill(affinity.DefaultFade.Vector))
	s.VisitChoices = still.Len()

	// Kate's whole month, in a still of her own
	month := newAffinityStill(nil)

	visits := journeys.History(journeys.Month(persona.Kate))
	for _, visit := range visits {
		for _, hit := range visit {
			month.Feed(affinity.Envelope(hit), hit.Events...)
		}
	}

	s.MonthTaste = readTaste(month.Distill(affinity.DefaultFade.Vector))
	s.MonthChoices, s.MonthVisits = month.Len(), len(visits)

	return s, nil
}

// readTaste is a distilled vector and the persona it is nearest to.
func readTaste(v personalization.Vector) tasteReading {
	return tasteReading{Vector: v, Reads: nearestPersona(v, persona.All())}
}

// consented is the consent cut the trace shows next to the affinity still's own: it keeps
// only events from batches whose shopper consented to personalization — a cut by where an
// event came from rather than by what it is, which only the envelope can answer.
func consented(env affinity.Envelope, _ testEvent) bool {
	return env.Personalization()
}

// summarize says what one infuser changed, in the terms of that infuser.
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
