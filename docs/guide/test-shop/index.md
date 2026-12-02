# Test shop

The tests run against a shop: `pkg/internal/mock` generates deterministic GA4 traffic
from a shop with two departments, women's fashion and home decoration. Personas with a
hidden taste browse it, open and buy what they like, request by request, while the shop
ranks every category with the personalization vector the affinity still distills from what
they did.

It is internal: test fixtures for this module, free to change, not an API. But it is
what the [exhibits](/guide/documentation) and these guides use to show the packages at work,
so it is split the way a real shop is, and these pages follow that split.

## Packages

| Package | What it is | Guide | Exhibit |
|---|---|---|---|
| `mock/taste` | the dimensions taste is described in | [Catalog](./catalog#dimensions) | |
| `mock/catalog` | what the shop sells: products, category tree, weights, `Score` | [Catalog](./catalog) | on the guide page |
| `mock/persona` | the four shoppers' tastes, and how a shopper picks | [Personas](./personas) | on the guide page, and [Rankings](./rankings) |
| `mock/shop` | category listings, ranked by a profile, and the GA4 events they report | [Shop](./shop) | [Shop](/exhibits/shop) |
| `mock/journeys` | a persona taken through the shop: a visit, or a month of them | [Journeys](./journeys) | [Journeys](/exhibits/journeys) |
| `mock/wire` | the Measurement Protocol envelope, and a visit as requests | [Events on the wire](./wire) | |
| `mock` | the fixtures in `testdata` and the images, built from all of the above | [Events on the wire](./wire#fixtures) | |

To browse the shop yourself, as one of the personas or with a taste of your own, open the
[playground](/playground): it ranks every category with this code, compiled to WebAssembly.

## Who knows what

```mermaid
flowchart TD
  mock["mock<br/>the fixtures"] --> journeys & wire & shop & persona & catalog
  journeys --> persona & shop & wire
  journeys --> affinity["pkg/distillery/stills/affinity"]
  persona --> catalog & taste
  shop --> catalog
  catalog --> taste
```

The arrows are imports (`wire` needs nothing but sesamy-go), and they carry the shop's
one rule: **the shop never sees a persona.** `shop` imports the catalog and nothing that
knows a shopper's taste. It ranks every category by a `shop.Profile`, the vector an
affinity still (`pkg/distillery/stills/affinity`) distills from the shopper's events so
far. Only `journeys` brings a persona and the shop together. The persona decides what
gets picked, and the shop has to learn it from the picks.

## In a test

```go
import (
    "github.com/foomo/schaumamoi/pkg/distillery/stills/affinity"
    "github.com/foomo/schaumamoi/pkg/internal/mock/persona"
    "github.com/foomo/schaumamoi/pkg/internal/mock/journeys"
)

visit := journeys.Buying(persona.Sofia)                // wire.Session: one request per event
month := journeys.History(journeys.Month(persona.Kate)) // []wire.Session, 7 visits

still := affinity.New(nil) // the shopper's still
for _, request := range visit {
    still.Feed(affinity.Envelope(request), request.Events...) // each request as sent
}
```
