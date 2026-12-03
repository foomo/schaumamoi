# Documentation

This site is a [VitePress](https://vitepress.dev) site in `docs/`, set up like the
other foomo projects' documentation: pages written by hand, and **exhibits** the tests
generate, shown on those pages.

## Exhibits from the tests

An exhibit is what a test shows of the code it checks: the shop's traffic, what the
distillery distills, the vector's fading, computed from the real code on every run.
Each package's `TestExhibit` hands its data to `pkg/internal/docs`, which renders the
exhibit's template (`templates/<name>.html`) into a fragment, `docs/.exhibits/<name>.md`,
and writes the product and persona images next to it, to `docs/.exhibits/images`.

A page shows an exhibit by including its fragment, with VitePress's
`<!--@include: …-->`. The pages are committed like any other: a page of its own under
`docs/exhibits/`, or a guide page that opens with its exhibit. The catalog and the
personas, and their rankings, open their guide pages; the others are pages of their own, for now. `docs.Exhibits` names
each exhibit and the page that shows it, because an included fragment's image paths
resolve against that page.

| Exhibit | What it shows |
|---|---|
| [Catalog](/guide/test-shop/catalog), on the guide page | the category tree, the dimensions and weights, every product with its copy and attractor |
| [Personas](/guide/test-shop/personas), on the guide page | each persona's taste and favourites, and how it chooses |
| [Rankings](/guide/test-shop/rankings), on the guide page | how each persona ranks the whole catalog |
| [Shop](/exhibits/shop) | every category as a new shopper sees it, and ranked by what one visit taught the shop |
| [Journeys](/exhibits/journeys) | journeys step by step, months of visits, and the shop's final rankings |
| [Distillery](/guide/distillery#how-the-still-works-step-by-step), on the guide page | how a still works, step by step: one visit traced through the affinity still's cut and infusers, and what it distills from the visit and from a month |
| [Affinity still](/exhibits/affinity) | what the affinity still reads (sessions, months, drift, detour, consent), how its vector fades and follows a changing intent (as `TestIntentPicksUpQuickly` checks it), and drawing off |

The fragments are git-ignored. They are test output, deterministic but rebuilt on every
run, so they never go stale in version control.

The exhibit styles and the chart hover live in the VitePress theme
(`docs/.vitepress/theme/exhibit.css` and `charts.ts`). The line charts are drawn as SVG
by `pkg/internal/docs/chart.go`, with a crosshair readout and a table view.

## The playground

The [playground](/playground) ranks the test shop in the browser with the shop's own Go
code. `pkg/internal/playground` holds what it needs, `Data` (tree, products, personas,
dimensions, weights), `Rank` (`shop.Category` sorted by affinity) and `Blend` (a taste made of
products, the weighted average of their vectors, for the playground's "From products" tab),
and its tests check that `Rank` is the shop's ranking for every persona and every category.
`pkg/internal/playground/wasm` exposes both to JavaScript, and `mise run docs:wasm` compiles
it to `docs/.exhibits/playground.wasm` (`GOOS=js GOARCH=wasm`), next to the `wasm_exec.js`
of the same toolchain. The page is a Vue component in the theme,
`docs/.vitepress/theme/playground/AffinityPlayground.vue`, which loads both; it scores
nothing itself, and sends nothing anywhere. It shows the product and persona
[photos](/guide/test-shop/catalog#photos), with a switch to the products' drawings;
`TestPlaygroundImages` copies both into the docs.

## Building and publishing

```shell
mise run docs        # go test, then vitepress build into docs/.vitepress/dist
mise run docs:dev    # go test, then vitepress dev
```

The `docs` workflow builds the site on pull requests and pushes to `main`, and deploys
it to GitHub Pages on `main`.
