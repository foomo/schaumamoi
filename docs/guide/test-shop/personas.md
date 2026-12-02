# Personas

`pkg/internal/mock/persona` is the four shoppers the traffic is generated for, each a
taste vector over the [catalog's dimensions](./catalog#dimensions). Here they are, as the
tests see them: each one's taste and favourite in every category. How each ranks the
whole catalog has a page of its own: [Rankings](./rankings).

<!-- written by the tests: TestExhibit renders it into docs/.exhibits/ -->
<!--@include: ../../.exhibits/personas.md-->

## Chosen to discriminate

```go
persona.All()   // Kate, Sofia, Lena, Mira
persona.Kate    // persona.Persona{Name, Description, Affinity}
```

Kate and Mira both dress for business but sit at opposite ends of classic and modern,
so occasion alone never decides the outcome. Both fashion rails compete in one ranking,
each product scored with its own category's weights, so each persona's top match is a
different product, and three of them are trousers. Kate's is a pair of trousers because
the trouser weights count tailoring more than the dress weights do:

| Persona | | Top match |
|---|---|---|
| Kate | conservative lawyer | Temple Pleated Trousers |
| Sofia | event host, glamour | Odette Tulle Ballgown |
| Lena | designer, dresses down | Haven Joggers |
| Mira | architect, contemporary business | Grid Cigarette Trousers |

`Persona.Occasion()` is the section of the shop a persona browses: its strongest
occasion dimension, not a field set per persona. `Persona.TopMatch(items)` is its
favourite among items, by `catalog.Score`.

## How a persona chooses

A persona decides what a shopper picks, and nothing else: the shop never sees it. A
shopper doesn't read a category listing to the end and take the optimum.
`Persona.Choose` scans the first `ScanDepth` (6) positions, considers what it likes well
enough (at least `GoodEnough`, 80%, of its favourite's score in that category listing)
and picks one, the earlier positions more likely: position *n* weighs 1/*n*. If nothing
near the top suits it, it scrolls on to its favourite. The pick is seeded, so the traffic
stays reproducible.

So a shopper does not always open the first product, nor, from a category listing not yet
ranked for it, necessarily its best match. Because the shop learns from what was opened, a
pick that is not the favourite feeds back into the ranking: Sofia lands on the sequin
cocktail dress on her first visit and the shop shows it first for a while, until she finds
her way to the tulle ballgown.

## Photos

Every persona is shown by a photo (`persona_kate.jpg` …): a whole-body portrait at home,
wearing her favourite piece, in a room with her favourite cushion, lamp and vase. Like the
product photos it is made by the photos command from a prompt fragment
(`persona_kate.prompt-fragment.md`), see [Photos](./catalog#photos).
