# Catalog

`pkg/internal/mock/catalog` is what the test shop sells: 216 products in a small category
tree, each with an attractor vector and a description saying the same thing in prose.
Here is every one of them, as the tests see it.

<!-- written by the tests: TestExhibit renders it into docs/.exhibits/ -->
<!--@include: ../../.exhibits/catalog.md-->

## Products

There are 72 dresses and 72 pairs of trousers, 24 of each per occasion, and 72 home
decoration pieces, 24 per category. Several products in each section suit each
persona, so a shopper has real alternatives to choose between. Names are shop-style, an
invented model name plus what the product is (`Halden Concrete Pendant`, `Odette Tulle
Ballgown`); the description, not the name, says what taste it serves.

```go
catalog.All()             // []catalog.Item, all 216
catalog.Fashion()         // dresses then trousers
catalog.HomeDecoration()  // cushions, lamps, vases
catalog.Dresses()         // one category
```

## Category tree

The GA4 category path carries the whole branch, e.g.
`Women's Fashion > Trousers > Business > Ankle`. Dresses come in mini, midi and maxi,
and trousers in cropped, ankle and full; home pieces stop at the category,
`Home Decoration > Lamps`. `Item.Category`, `Item.Occasion` and `Item.Length` read the
facets back out of the path rather than storing them twice.

Categories are where products are offered: entry points to browse and choose from, not
a signal about the shopper. What the shopper selects, views and buys is the signal.
How the shop lists them is the [shop](./shop)'s business.

## Dimensions

One `personalization.Vector` carries taste across every category, in the dimensions of
`pkg/internal/mock/taste` (`taste.Business`, `taste.Cozy` …). The vector is sparse: an
item carries only the dimensions that describe it. Dresses and trousers speak largely
the same dimensions, so taste carries between them. Home decoration shares some
(modern, classic, minimalistic, bohemian, opulent, romantic, retro, edgy, bold,
colourful), never uses the fashion-only ones (business, festive, casual, feminine,
structured) and adds its own (cozy, natural, industrial). So what the shop learns from
clothes reaches the home department only through what the two share, and the rest is
learned from home picks.

## Weights and `Score`

Every product is scored in its own category's weights: `catalog.Score(taste, item)` is
the weighted dot product of a taste and the item's attractor under
`catalog.CategoryWeights(item.Category())`. It is the one scorer the shop ranks with
and the personas choose by. Each department states what it looks at, and each category
overrides only where it differs. A category then looks only at the part of the vector
space its own products speak: no cushion is industrial, so cushions don't weigh
industrial, whatever home decoration does. The exhibit above shows every department's
base weights and every category's own, next to its products;
[Personalization](../personalization#weights-per-category) explains how they are scaled.

## Photos

Every product and every persona is shown by a photorealistic photo, generated on
[Replicate](https://replicate.com) with `google/nano-banana-2.1` and committed as it
was delivered: `Item.ImagePath()` and `Persona.ImagePath()` (`dress_01.jpg`,
`persona_kate.jpg` …, in `pkg/internal/mock/testdata/images`). `TestPhotos` checks that
none is missing.

Each photo has a prompt fragment next to it, `<name>.prompt-fragment.md`: a few sentences
of what the photo shows, written by hand and kept (`go generate` never touches them;
`TestPromptFragments` checks that everything has one). A product's fragment is written from
its description and vector, so a photo that looks wrong for its copy points at its
fragment. A persona's says how she looks, what she wears (her favourite piece) and her room
(her favourite cushion, lamp and vase).

`pkg/internal/mock/photos` is the command that makes them. Its `prompt.tmpl` is the one
system prompt: it wraps each fragment into the full prompt, and says how every photo looks.
Fashion is worn by a model on a plain backdrop tinted by occasion, never on a hanger; home
pieces stand alone; a persona is photographed whole, at home. For every fragment without a
`.jpg` next to it, it generates one, eight at a time, and writes it there; run it again and
it picks up where it left off. To redo a photo, delete it and run the command again.

```sh
mise run photos -- --dry-run --limit 3          # print three full prompts, call nothing
REPLICATE_API_TOKEN=r8_… mise run photos -- --only 'dress_0*'
REPLICATE_API_TOKEN=r8_… mise run photos        # everything still missing
```

`--limit n` caps how many it generates, `--only` takes a glob of image names,
`--concurrency` and `--model` change the defaults. The token is read from
`REPLICATE_API_TOKEN`; to keep it out of the shell history, put it in the git-ignored
`.mise.local.toml` under `[env]`. Before generating anything, the command reads the model's
input schema and stops if it doesn't take the prompt, aspect ratio and format it sends.

## Drawings

Every product also draws its own picture: `Item.SVG()`, written to `Item.DrawingPath()`
(`dress_01.svg` …) with the fixtures. The [playground](/playground) can switch to them;
the exhibits show the photos. Nothing is drawn per id. A dress hangs on a shoulder hanger:
its hem comes from its length, its waist, flare, sleeves and neckline from its attractor.
Trousers hang from a clip hanger: the leg length comes from the length facet, the leg
width from the attractor (palazzo wide, cigarette tapered). Colour comes from the
variant, and the fabric finish (sequins, velvet, silk, tulle, print, check, brocade,
denim, pleats, pockets) from the material the description names. Home pieces stand on
their own: the shape comes from the category, the form from the copy (a pendant hangs,
a ginger jar has its lid) and so does the finish (tassels, cable knit, a pleated shade,
swirled glass). Change the data and the drawing follows. Where the copy names a shape the
drawing can't show, such as an arc floor lamp or a round cushion, the photo follows the
copy.
