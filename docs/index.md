---
layout: home

hero:
  name: schaumamoi
  text: Distill GA4 events into per-user state
  tagline: Feed each user's events into a still, from a JetStream stream or a database replay. Cut what doesn't matter, infuse what you know, draw off what's stale, and distill as many states as you have recipes. Proven against a shop full of generated traffic.
  image:
    src: /logo.png
    alt: 'schaumamoi — a Woipertinger in a Bavarian hat reading a ticker tape: "Schau ma moi"'
  actions:
    - theme: brand
      text: Get Started
      link: /guide/getting-started
    - theme: alt
      text: The Distillery
      link: /guide/distillery
    - theme: alt
      text: See the Exhibits
      link: /exhibits/shop
    - theme: alt
      text: Try the Playground
      link: /playground

features:
  - title: A still per user
    details: Feed it events as they arrive. The cut keeps what matters, the infusers add what's known about each event, once, on the way in. What stays is ready for any question.
    link: /guide/distillery
  - title: Distilled by recipes
    details: A recipe reduces a still to a state of its own type, as a pure read, as often as you like. One user's events answer taste, visits and phases without being fed twice.
    link: /guide/distillery
  - title: Drawn off by rules
    details: Forget by age, by session, by kind or by count, as a standing policy after every feed or on request. Rules are small and compose with Any, All and Not.
    link: /guide/distillery#drawing-off
  - title: A vector that follows intent
    details: The affinity still distills a shopper's taste. It fades per choice and lets go of the past when the intent changes, picked up on the first visit for a strong change.
    link: /guide/vector
  - title: Visits and phases
    details: Recipes for any stamped still group events into visits and cut a history into phases of steady taste, recovering who the shopper was, and when.
    link: /guide/visits
  - title: A shop to test against
    details: Deterministic GA4 traffic from a two-department shop. Personas with hidden taste browse, choose and buy, request by request, while the shop ranks every category by what the still distills.
    link: /guide/test-shop/
---

## How it works

Events come in from wherever they live: a NATS JetStream stream as they happen, or a
replay from a database. Each user gets a **still**, and every event is worked on once,
on arrival:

| | |
|---|---|
| **feed** | events go into the user's still, a batch at a time, in arrival order |
| **cut** | what isn't worth keeping is cut, and gone |
| **infuse** | what is known about each kept event (its time, its session, its taste) is infused into it |
| **distill** | a recipe reduces the still to a state, as often as you like, with any recipe |
| **draw off** | what the still should no longer hold is drawn off, by composable rules |

A shopper's month, fed into the affinity still and distilled two ways. This is the
package's [runnable example](https://github.com/foomo/schaumamoi/blob/main/pkg/distillery/stills/affinity/example_test.go),
output included:

```go
still := affinity.New(nil)
for _, visit := range month {
    for _, request := range visit {
        still.Feed(affinity.Envelope(request), request.Events...) // a sesamy-go payload, as it comes
    }
}

vector := still.Distill(affinity.DefaultFade.Vector)                     // the taste
phases := still.Distill(affinity.Phases(affinity.DefaultPhaseThreshold)) // who, and when

still.DrawOff(affinity.Rules.InSession(month[0].ID()))                   // forget a visit

// fed 7 visits, kept 65 choices
// the vector leads with classic, the month is 1 phase
// forgetting the first visit draws off 9 choices
```

## Try it: the affinity playground

The [playground](/playground) is the test shop in your browser. Browse its categories as
Kate, Sofia, Lena or Mira, or move the sliders of a personalization vector yourself, and
watch every listing re-rank as you go. The ranking is not a copy: it is the shop's own Go
code, compiled to WebAssembly. Nothing is tracked.

## Exhibits from the tests

The exhibits are written by the test suite: every one is computed from the real code on
every run, every product and persona shown by its image, every claim
next to the test that checks it.

- [Catalog](/guide/test-shop/catalog) and [Personas](/guide/test-shop/personas), at the top of
  their guide pages, and [Shop](/exhibits/shop) and [Journeys](/exhibits/journeys): the test
  shop, package by package
- [Distillery](/guide/distillery#how-the-still-works-step-by-step), in its guide: how a still works, step
  by step
- [Affinity still](/exhibits/affinity): what it reads from a shopper's traffic, how its vector
  follows a changing intent, and what drawing off does to it

*Schau ma moi*: Bavarian for "let's have a look". Or, at a distillery, a taste.
