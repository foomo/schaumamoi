# Distillery

GA4 events reach schaumamoi from a stream (NATS JetStream) or as a replay from a
database. `pkg/distillery` is the step in between: per user, it takes the events in,
works on them once, and keeps them ready for any number of states to be distilled from
them: a taste vector, the visits, the phases of a history.

| Word | What happens | API |
|---|---|---|
| **feed** | events go into the user's still, a batch at a time, in arrival order | `Still.Feed(envelope, events...)` |
| **cut** | what isn't worth keeping is cut, and gone | `Config.Cut` |
| **infuse** | what is known about each kept event is infused into it, once | `Config.Infusers` |
| **distill** | a recipe reduces the infused events to a state of its own type | `Still.Distill(recipe)` |
| **draw off** | what the still should no longer hold is drawn off, by a rule | `Config.DrawOff`, `Still.DrawOff(rule)` |

```mermaid
flowchart LR
  js[JetStream stream] --> feed
  db[(database replay)] --> feed
  feed --> cut --> infuse --> still[("one still<br/>per user")]
  still -- "distill(recipe)" --> s1([a state])
  still -- "distill(recipe)" --> s2([another state])
  still -. "draw off(rule)" .-> off[drawn off]
```

```go
still := distillery.New(distillery.Config[Envelope, Params, Infusion]{
    Cut:      keep,      // which events are kept at all
    Infusers: infusers,  // what is infused into each one, in order
    DrawOff:  policy,    // what is drawn off again, after every feed
})

still.Feed(envelope, events...)    // cut and infuse, once, on arrival
spirit := still.Distill(recipe)    // a pure read, as often as you like
still.DrawOff(rule)                // and on request
```

- **Cut and infused once.** `Feed` runs the cut and then the infusers on every event
  as it arrives, and keeps the result. Distilling never infuses again, no matter how
  often or how late it runs.
- **One still, many recipes.** A recipe reduces the infused events to whatever state it
  describes, and the state's type belongs to the recipe. One user's events can answer
  unrelated questions (taste, visits, phases of a history) without being fed twice.
  Unlike a real run, distilling uses nothing up.
- **The envelope exists on the way in only.** Each batch comes with an envelope: what
  the routing stage knows beyond the events, such as time, session and consent. The cut
  and the infusers see it, but the still doesn't keep it. Whatever a recipe needs from
  it, an infuser copies into the infusion.
- **Anything relative to now belongs in a recipe.** An infusion is fixed on the way in,
  so recency (decay, fading) is computed when distilling, with "now" handed in rather
  than read off the clock.

## How the still works, step by step

One mechanism, shown with the two stills this module has, side by side: the [affinity
still](#affinity-still), one per shopper, which learns a taste, and the [popularity
still](#popularity-still), one for the shop, which counts everybody's choices. Both are
fed the same visit of Kate's, request by request: what each cut keeps, what each infuser
makes of the same event, how each forgets, and what each distills, from the visit and
from a month.

<!-- written by the tests: TestExhibit renders it into docs/.exhibits/ -->
<!--@include: ../.exhibits/distillery.md-->

## Drawing off

What goes in doesn't have to stay. A `Rule` decides, event by event, what the still
should no longer hold, and it runs two ways:

- **As a standing policy.** `Config.DrawOff` returns a rule for each batch's envelope,
  and the still draws it off after every feed. The batch's time is the still's "now",
  so the policy is judged against the stream, not against the clock.
- **On request.** `Still.DrawOff(rule)` draws off what the rule selects, and reports how
  many events it removed: a session the user asked to forget, everything once consent
  is withdrawn.

Rules are small and compose. They are built from a `Rules` value, which fixes the
still's type arguments once, since Go can't infer them from a rule's own arguments. A
still package declares one, e.g. `var Rules distillery.Rules[any, Infusion]`:

| Rule | Draws off |
|---|---|
| `KeepLast(n)` | everything but the newest `n` |
| `Named(names...)` | events with one of these names |
| `Where(pred)` | whatever `pred` selects, e.g. by something in the infusion |
| `Any(rules...)`, `All(rules...)`, `Not(rule)` | either, both, or the opposite |

Every rule in a composition sees each event's position as it was before the draw-off
began, so the result doesn't depend on the order of the rules. What remains keeps its
arrival order, and drawing off never rewrites a slice a recipe was handed earlier.

Time and session are shared by every still: `pkg/distillery/stamp` has the `Stamp` an
infusion embeds, the infuser `stamp.Infuse` that copies it off the envelope, and
`stamp.Rules`, which adds `OlderThan(now, age)` and `InSession(id)` to the rules above.
The affinity still declares `var Rules stamp.Rules[any, Infusion]` and that is all: no
rule of its own. A policy that forgets browsing after two weeks but keeps what went into
the cart:

```go
DrawOff: func(env affinity.Envelope) affinity.Rule {
    r := affinity.Rules
    browsing := r.Named(sesamy.EventNameSelectItem, sesamy.EventNameViewItem)

    return r.Any(
        r.KeepLast(affinity.DefaultKeep),
        r.All(browsing, r.OlderThan(env.Stamped().At, 14*24*time.Hour)),
    )
},
```

The cut, by contrast, never forgets by time: it judges each event once, on its own, and
what it cuts never gets in.

## Where things live

```mermaid
flowchart TD
  subgraph distillery["pkg/distillery: Still, Rules"]
    stamp["stamp<br/>time and session: Infuse, Rules.OlderThan, Rules.InSession"]
    subgraph stills["stills/"]
      affinity["affinity<br/>the taste still the shop ranks with"]
      popularity["popularity<br/>how popular each product is, shop-wide"]
      coviews["coviews<br/>which products are viewed together, shop-wide"]
    end
    subgraph recipes["recipes/"]
      visits["visits<br/>visits and phases, for any stamped still"]
    end
  end
  affinity --> stamp
  affinity --> visits
  visits --> stamp
```

The arrows are imports. `pkg/distillery` itself, the `Still` with `Feed`, `Cut`,
`Infuse`, `Distill`, `DrawOff` and `Rules`, imports none of them.

A package under `stills/` is one still's setup: its `Infusion`, its cut and infusers,
`New`, and the recipes and rules that read what it infuses. A package under `recipes/`
holds recipes that work on any still whose infusion meets their constraint, such as
`visits` on any stamped still. New stills (what a shopper was shown, what they are worth,
how far their visits get) go under `stills/`, next to `affinity`, `popularity` and `coviews`.

A still is fed whatever stream it is given. The affinity still is fed one shopper's
events, so there is one per shopper; the popularity and coviews stills are fed
everybody's, so there is one of each for the shop.

## Affinity still

`pkg/distillery/stills/affinity` is the still the shop uses: a fixed setup on top of
`pkg/distillery`.

- **Envelope:** the sesamy-go envelope itself. `affinity.Envelope` is `mpv2.Payload[any]`
  as a type of its own, so a payload off the stream converts for free,
  `still.Feed(affinity.Envelope(payload), payload.Events...)`, and nothing in it is lost.
  It adds the two readings the still needs: `Stamped()` (`timestamp_micros` and
  `session_id`) and `Personalization()` (whether the consent grants personalization
  storage).
- **Cut:** it keeps only a shopper's choices (`select_item`, `view_item`,
  `add_to_cart`), never category listings. Category listings are what the shop offered,
  not what the shopper chose.
- **Infusers:** `Stamp` copies each choice's time and session off the envelope (the
  shared `stamp.Infuse`), `AddAttractors` sums the attractors of its items into one taste
  vector, and `WeighByIntent` weighs it: a selection or view counts once, a cart three times.
- **Recipes:** `Flat` sums everything, `Decayed` fades by time, and `Fade.Vector`
  fades per choice. `Fade.Vector` is [the personalization vector](/guide/vector) the
  shop ranks every category with. `Phases` cuts a history into [phases of steady
  taste](/guide/visits).
- **Draw off:** it holds the newest `DefaultKeep` (1000) choices, and draws off the rest
  after every feed.

The [step-by-step trace](#how-the-still-works-step-by-step) above draws this setup from the code,
and the [affinity still exhibit](/exhibits/affinity) shows what it reads back from traffic.

## Popularity still

`pkg/distillery/stills/popularity` tells how popular each product is. It is fed every
shopper's choices, and keeps no session and no taste: only when a choice was made, which
products it was about, and how much it counts.

```go
p := popularity.DefaultPopularity     // or a Popularity of your own
still := p.New()

still.Feed(popularity.Envelope(payload), payload.Events...)  // everybody's traffic
ranking := still.Distill(p.Ranking(now))                       // most popular first
```

- **Cut:** it keeps the choices `Weights` names (selections, views and carts by
  default) and cuts everything else, category listings included.
- **Infusers:** `Stamp` copies the batch's time, nothing else of the envelope.
  `Weigh` takes the ids of the event's items and the weight of its kind: by default a
  selection counts 1, a view 2, an add to cart 5.
- **Recipes:** `Scores(now)` sums each product's weights, every choice faded by its age
  with `HalfLife` (one week by default; zero for no fading). `Ranking(now)` orders the
  products by it, ties by item id.
- **Draw off:** after every feed, choices older than `Window` (four weeks by default,
  measured from the batch fed) are drawn off. Zero keeps everything.

The [popularity still exhibit](/exhibits/popularity) feeds it the whole test shop's
traffic: the ranking with the default fade and without it, and what a shorter window
draws off.

## Coviews still

`pkg/distillery/stills/coviews` tells which products are viewed together: for every two
products, in how many visits both were viewed. Like the popularity still it is fed every
shopper's traffic. Unlike it, the visit is all that matters: two views count together only
if the same shopper made them in the same session.

```go
c := coviews.DefaultCoviews           // or a Coviews of your own
still := c.New()

still.Feed(coviews.Envelope(payload), payload.Events...)  // everybody's traffic
pairs := still.Distill(coviews.Pairs())                   // most frequent first
with := still.Distill(coviews.With(itemID))               // viewed together with one product
```

- **Cut:** it keeps the events `Events` names (`view_item` by default) and cuts
  everything else.
- **Infusers:** `Stamp` copies the batch's time and its visit: the client id and the
  session id together, since GA4 numbers sessions per client and two shoppers' sessions
  can share an id. `Items` takes the ids of the event's items.
- **Recipes:** `Pairs()` counts, for every two products, the visits that viewed both; a
  product viewed twice in one visit counts once. `With(itemID)` does the same for the
  products viewed with one. Both order most frequent first, ties by item id. Views without
  a session belong to no visit and pair with nothing.
- **Draw off:** after every feed, views older than `Window` (four weeks by default,
  measured from the batch fed) are drawn off. Zero keeps everything.

The [coviews still exhibit](/exhibits/coviews) feeds it the whole test shop's traffic:
every pair it finds, and what each persona's favourite was viewed with.
