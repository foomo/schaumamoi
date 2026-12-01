package distillery_test

import (
	"testing"

	"github.com/foomo/schaumamoi/pkg/distillery"
	"github.com/foomo/schaumamoi/pkg/distillery/recipes/visits"
	"github.com/foomo/schaumamoi/pkg/distillery/stills/affinity"
	"github.com/foomo/schaumamoi/pkg/internal/mock/catalog"
	"github.com/foomo/schaumamoi/pkg/internal/mock/journeys"
	"github.com/foomo/schaumamoi/pkg/internal/mock/persona"
	"github.com/foomo/schaumamoi/pkg/internal/mock/shop"
	"github.com/foomo/schaumamoi/pkg/personalization"
	"github.com/foomo/sesamy-go/pkg/sesamy"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The still under test is the affinity still the shop ranks with (pkg/distillery/stills/affinity). The
// short names below are the tests' own for its parts, so the tests read as they always
// did: what is kept, how it is infused, and what is distilled.
type (
	envelope = affinity.Envelope
	infusion = affinity.Infusion

	testEvent   = sesamy.Event[any]
	testInfused = affinity.Infused
	testInfuser = affinity.Infuser
	testCut     = affinity.Cut
	testConfig  = distillery.Config[envelope, any, infusion]
	testStill   = affinity.Still
)

var (
	addAttractors    = affinity.AddAttractors
	weighByIntent    = affinity.WeighByIntent
	affinityInfusers = affinity.Infusers
	intentWeight     = affinity.Weights
	choices          = affinity.Choices
	newAffinityStill = affinity.New
	flat             = affinity.Flat
	decayed          = affinity.Decayed
)

// kateJourney is the stream the still will actually see: heterogeneous GA4 events
// type-erased to sesamy.Event[any], as sesamy-go hands them downstream.
func kateJourney() []testEvent {
	return journeys.Buying(persona.Kate).Events()
}

// byName counts kept events by name: what a cut let in, at a glance.
func byName(events []testInfused) map[sesamy.EventName]int {
	out := map[sesamy.EventName]int{}
	for _, e := range events {
		out[e.Event.Name]++
	}

	return out
}

// nearestPersona is the persona whose taste the affinity is closest to, ties broken by
// name so the result is stable.
func nearestPersona(aff personalization.Vector, personas []persona.Persona) persona.Persona {
	var (
		best  persona.Persona
		score personalization.Value
	)

	for i, p := range personas {
		v := aff.Cosine(p.Affinity)
		if i == 0 || v > score || (v == score && p.Name < best.Name) {
			best, score = p, v
		}
	}

	return best
}

// choicesIn is what the affinity still keeps of events: the choices, in order.
func choicesIn(events []testEvent) []testEvent {
	var out []testEvent

	for _, e := range events {
		if choices(envelope{}, e) {
			out = append(out, e)
		}
	}

	return out
}

// TestFeedWithoutCutKeepsEverything pins the zero-value config: a still that
// only collects must not have to write a keep-everything cut, and must not panic.
func TestFeedWithoutCutKeepsEverything(t *testing.T) {
	t.Parallel()

	events := kateJourney()

	p := distillery.New(testConfig{})
	require.NotPanics(t, func() { p.Feed(envelope{}, events...) })

	assert.Equal(t, len(events), p.Len())
	assert.Empty(t, p.Distill(flat), "no infusers, no infusion")
}

// TestInfusersFoldInOrder uses the fact that the affinity infusers do not commute:
// weighting before anything has been collected scales an empty vector.
func TestInfusersFoldInOrder(t *testing.T) {
	t.Parallel()

	pick := persona.Kate.TopMatch(catalog.All())
	cart := []testEvent{shop.AddToCart(pick).AnyEvent()}

	distill := func(infusers ...testInfuser) personalization.Vector {
		p := distillery.New(testConfig{Infusers: infusers})
		p.Feed(envelope{}, cart...)

		return p.Distill(flat)
	}

	inOrder, reversed := distill(addAttractors, weighByIntent), distill(weighByIntent, addAttractors)

	require.NotEmpty(t, pick.Attractor)
	for dimension, v := range pick.Attractor {
		assert.InDelta(t, float64(v*intentWeight[sesamy.EventNameAddToCart]), float64(inOrder[dimension]), 1e-6, "addAttractors, weighByIntent: %s", dimension)
		assert.InDelta(t, float64(v), float64(reversed[dimension]), 1e-6, "weighByIntent, addAttractors: %s", dimension)
	}
}

// TestDistillIsRepeatable is the regression. Infusion happens once, on arrival, so
// distilling state is a pure read: the affinity must not drift with the number of distills,
// and distilling must not write through into the infusions it was handed.
func TestDistillIsRepeatable(t *testing.T) {
	t.Parallel()

	p := newAffinityStill(nil)
	p.Feed(envelope{}, kateJourney()...)

	infusions := func(events []testInfused) []personalization.Vector {
		out := make([]personalization.Vector, 0, len(events))
		for _, e := range events {
			out = append(out, clone(e.Infusion.Affinity))
		}

		return out
	}

	before := p.Distill(infusions)
	first := p.Distill(flat)

	require.NotEmpty(t, first)
	for i := range 4 {
		assert.Equal(t, first, p.Distill(flat), "distill %d", i+2)
	}
	assert.Equal(t, before, p.Distill(infusions), "distilling modified the still")
}

// TestFeedAfterDistillDoesNotReinfuse is the other half of the regression: a later
// batch must not drag the infusers back over events that were already folded. Intent scales,
// so an event infused twice would carry its weight squared.
func TestFeedAfterDistillDoesNotReinfuse(t *testing.T) {
	t.Parallel()

	first, second := kateJourney(), journeys.Browsing(persona.Lena).Events()

	p := newAffinityStill(nil)
	p.Feed(envelope{}, first...)
	require.NotEmpty(t, p.Distill(flat))
	p.Feed(envelope{}, second...)

	got := p.Distill(func(events []testInfused) []personalization.Vector {
		out := make([]personalization.Vector, 0, len(events))
		for _, e := range events {
			out = append(out, e.Infusion.Affinity)
		}

		return out
	})

	// Stated per event against a still that saw only that event, so a doubled first
	// batch cannot hide behind anything in the second.
	all := choicesIn(append(append([]testEvent{}, first...), second...))
	require.Len(t, got, len(all))
	for i, e := range all {
		fresh := newAffinityStill(nil)
		fresh.Feed(envelope{}, e)

		assert.Equal(t, fresh.Distill(flat), got[i], "event %d (%s)", i, e.Name)
	}
}

// TestOneStillManyRecipes is what moving Spirit off the still buys: recipes of unrelated
// types — counts by name, a persona, visits — over a single feed.
func TestOneStillManyRecipes(t *testing.T) {
	t.Parallel()

	p := newAffinityStill(nil)
	p.Feed(envelope{}, kateJourney()...)

	assert.Equal(t, map[sesamy.EventName]int{
		sesamy.EventNameSelectItem: 7,
		sesamy.EventNameViewItem:   2,
		sesamy.EventNameAddToCart:  1,
	}, p.Distill(byName))

	assert.Equal(t, persona.Kate.Name, p.Distill(func(events []testInfused) persona.Persona {
		return nearestPersona(flat(events), persona.All())
	}).Name)

	assert.Len(t, p.Distill(visits.Of[any, infusion]), 1, "one journey, one visit")
}

// TestDistillIsDeterministic pins the float summation: the same still must give a
// bit-identical affinity every time, and so must a second still fed the same stream,
// for the reason Vector.Score sorts its dimensions.
func TestDistillIsDeterministic(t *testing.T) {
	t.Parallel()

	p := newAffinityStill(nil)
	p.Feed(envelope{}, kateJourney()...)

	want := p.Distill(flat)
	for range 8 {
		assert.Equal(t, want, p.Distill(flat))

		again := newAffinityStill(nil)
		again.Feed(envelope{}, kateJourney()...)
		assert.Equal(t, want, again.Distill(flat))
	}
}

func clone(m personalization.Vector) personalization.Vector {
	out := make(personalization.Vector, len(m))
	for dimension, v := range m {
		out[dimension] = v
	}

	return out
}
