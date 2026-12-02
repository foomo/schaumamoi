# Shop-wide aggregation

A working note, not documentation: ideas for shop-wide counts such as popularity and
"viewed together", collected while building and then removing them as stills
(December 2026). Nothing here is implemented.

## Decision so far

Popularity and coviews were built as stills under `pkg/distillery/stills/` and removed
again in `1986032`. The code is in the history if it helps:

- `98b9b7c`: `stills/popularity`, a weighted, faded count per product with a time window;
- `1037684`: `stills/coviews`, the visits per pair of products viewed together.

They are not stills. They are aggregation, and should be designed on their own.

## Still or aggregation?

A still keeps individual events, with what was derived from them on arrival, so that
several recipes can read the same history, often in order. Something is a still when:

- its state is per key (one shopper) and small;
- order or individual events matter to its readings (fade per choice, phases);
- several readings come from the same history;
- it has to be current within the request lifecycle, e.g. while the shopper is still in
  the visit;
- forgetting is about individual events: a consent cut, one visit forgotten on request.

The affinity still is all of that. Popularity and coviews are none of it:

- **Popularity** is a weighted sum per product. Nothing reads individual events and order
  doesn't matter; the kept events are a queue in front of a `+=`.
- **Coviews** is a group by visit followed by a count. What a visit is, is a grouping key,
  not a sequence.
- Both run **outside the request lifecycle**, as background jobs with an update cycle of
  one hour, or five minutes at the extreme.
- Both are **sums that merge**: across windows, machines, Go or SQL.

## What is shared: decoding the events

The real overlap between stills and aggregations is in preprocessing. The affinity still,
popularity and coviews each decoded the same things from a GA4 event, each in its own way:

- **when:** the envelope's time;
- **which visit:** client id and session id together;
- **what kind of choice:** selection, view, add to cart;
- **which products:** the item ids.

That belongs in one place: a decoding from mpv2 payloads to a plain record, something like
`Choice{At, Visit, Kind, Items}`. Stills use it in their cut and infusers; aggregations
take it as input.

Two details found on the way:

- **A visit is client plus session.** GA4 numbers sessions per client, so two shoppers'
  sessions can share an id. In the test shop every persona's visit at the same time has
  the same session id. The affinity still's stamp uses the session alone, which is fine
  only because one still holds one shopper.
- **Item ids need JSON, not `DecodeParams`.** Off the wire the params are a plain map, but
  in memory `catalog.Item` embeds `params.Item` untagged, and mapstructure does not inline
  an untagged embedded field, so `item_id` comes back empty. Marshalling to JSON and back
  reads both.

## Design sketch

### Windows of mergeable aggregates

Aggregate per time window (an hour, a day), store each window's aggregate, and merge the
windows when reading. Memory is bounded by one window; a restart re-reads only the open
window; the retention window is dropping the oldest aggregate.

A window's aggregate must merge by addition, so it is always **complete counts**:

- **popularity:** the weighted count per product, unfaded;
- **coviews:** visits, visits per product, visits per pair.

What does not merge is computed once, from the merged counts: rankings, top-N lists
(truncating loses counts that would have crossed the cut-off), and ratios such as Jaccard
and lift.

**Fading** happens at merge time, per window by its age. With hourly windows and a
half-life of a week, the error against fading each event is negligible.

**Rollup:** merge complete hours into a day once, so a run merges at most 28 days plus 24
hours instead of 672 hours. A five-minute cycle adds one more level.

### Visits that cross window boundaries

Coviews counts once per visit. A visit from 10:50 to 11:20, split by event time, either
loses the pairs across the boundary or counts the visit twice.

So assign a visit to the window its session **started** in, and **seal** a window only when
its sessions can have ended: its end plus the session timeout (30 minutes in GA4). Until
then its counts are provisional. With a five-minute cycle, the latest hour is provisional
and gets recomputed until it seals.

Popularity counts per event and has no such problem: plain event-time windows are exact.

### Readings from merged counts

Notation, all counted in visits: `N` all visits, `A` and `B` the visits that viewed each
product, `AB` the visits that viewed both.

| reading | formula | what it says |
|---|---|---|
| count | `AB` | how often together; favours products that are everywhere |
| Jaccard | `AB / (A + B − AB)` | the share of either product's visits that had both, 0 to 1 |
| lift | `AB · N / (A · B)` | together compared with chance: 1 none, above 1 attract, below 1 repel |
| confidence | `AB / A` | "viewed this, also viewed": directional, still favours bestsellers |

An example, over 1,000 visits: a bestseller X in 400, a lamp L in 20, trousers T in 25; L
and T together 10 times, L and X 12 times.

- count: L & X 12 beats L & T 10, wrongly, because 40% of visits view X anyway;
- Jaccard: L & T 0.29, L & X 0.03;
- lift: L & T 20, L & X 1.5;
- confidence L → X 0.6, L → T 0.5.

Lift explodes for rare products (two products seen once each, together, score `N`), so it
needs a minimum count. Jaccard with a minimum count suits lists shown to shoppers; lift
suits finding real associations, e.g. for merchandising.

## Go or ClickHouse

With windows, Go no longer has to hold weeks of events: an hour of a shop with 500k
visits a day is about 20k visits. The question becomes where the windows' aggregates
live:

- **a store of our own** (files, a key-value store, Postgres): all semantics stay in tested,
  documented Go, with the test shop as the spec;
- **ClickHouse as the sink**, a `SummingMergeTree` the windows append to: Go does the
  per-visit logic, ClickHouse the storage, retention (`TTL`), merging and ad hoc queries;
- **ClickHouse all the way**, if the events land there anyway. A materialized view sees
  only the block being inserted and misses pairs across batches of one visit, so pairs
  come from a periodic job over closed sessions. A sketch, never run against a real
  schema:

```sql
INSERT INTO coview_pairs  -- SummingMergeTree((day, a, b)), TTL day + INTERVAL 28 DAY
SELECT day, pair.1 AS a, pair.2 AS b, count() AS visits
FROM (
  SELECT toDate(min(ts)) AS day, arraySort(groupUniqArray(item_id)) AS items
  FROM views
  WHERE ts >= {from} AND ts < {to}                       -- visits closed in this run
  GROUP BY client_id, session_id
)
ARRAY JOIN arrayFlatten(arrayMap(i -> arrayMap(j -> (items[i], items[j]),
                                              range(i + 1, length(items) + 1)),
                                 range(1, length(items) + 1))) AS pair
GROUP BY day, a, b
```

Either way, the shop does not ask the aggregation store on every page view: each run
exports the top N per product to whatever serves the shop.

Even with ClickHouse, a Go version is worth keeping as the **specification**: it defines the
semantics exactly, is tested and documented with the test shop, and an integration test
can feed the same traffic into ClickHouse and assert the same results.

## What to build, when it comes to it

1. The shared decoding: GA4 payload to choice records, with the visit key defined once.
2. Mergeable aggregates with `Merge`: a popularity tally, coviews counts.
3. Windowing: tumbling by event time or by visit start, sealing, rollup, fading by age.
4. Readings from merged counts: ranking, pairs, Jaccard and lift with a minimum count.
5. The key test, and an exhibit from it: the test shop's month fed window by window and
   merged equals the same month aggregated at once. Exact for counts, within a small
   tolerance for faded popularity.

The test shop won't show what Jaccard and lift correct for: each product there is viewed
by one persona only, so there is no bestseller. It needs a few journeys that view one
popular product on top of the persona traffic.

## Open questions

- **Traffic:** visits per day, catalog size.
- **Where events land:** ClickHouse already, or only JetStream?
- **Freshness:** is hourly enough, or are five-minute provisional windows needed?
- **Go's role:** the production path, or the specification for ClickHouse?
- **Name and place** of the aggregation package: inside the distillery metaphor, or
  deliberately outside it, to say it is not a still.
