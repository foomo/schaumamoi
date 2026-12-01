# Shop

`pkg/internal/mock/shop` is the shop's side of the traffic: the category listings it
renders, and the GA4 events reporting them — `view_item_list`, `select_item`,
`view_item`, `add_to_cart`. It ranks by what a shopper has done, never by who the shopper
is: the package does not import a persona. The [shop exhibit](/exhibits/shop) shows every
category listing, and the same department ranked for four shoppers after one visit each.

## Categories

A category is a set of products, not a filter on them: the shopper browses to a category
by its path in the tree, narrows it with filters, and the shop sorts it into a category
listing.

```go
l := shop.Category(shop.PathDresses, shop.Filters{Occasion: "festive"}, shop.Neutral)
// shop.Listing{Path, Category, Filters, Sorting, Items}

l.ID()     // "womens-fashion/dresses"
l.Query()  // "occasion=festive&sort=affinity"
l.Items    // the festive dresses, in the sorting's order
```

The path is the list id; the root of the tree is all products:

| Category | Path | List id |
|---|---|---|
| All Products | `shop.PathAllProducts` | `all-products` |
| Women's Fashion | `shop.PathWomensFashion` | `womens-fashion` |
| Dresses | `shop.PathDresses` | `womens-fashion/dresses` |
| Trousers | `shop.PathTrousers` | `womens-fashion/trousers` |
| Home Decoration | `shop.PathHomeDecoration` | `home-decoration` |
| Cushions | `shop.PathCushions` | `home-decoration/cushions` |
| Lamps | `shop.PathLamps` | `home-decoration/lamps` |
| Vases | `shop.PathVases` | `home-decoration/vases` |

`shop.PathOf(category)` is the path of a category by name. A path that is not in the
tree panics. Items always come from the catalog through `shop.Category`, never
hand-picked, so a fixture cannot report items that contradict the filters it claims.

## Ranking by what was learned

Every category is ranked by a `shop.Profile`: the shopper's personalization vector as the
affinity still distills from their events so far, and how many events went into it.
The shop keeps no learner of its own. A shopper with no events has a neutral profile,
under which every product scores the same, so a first category listing comes in
catalog order.

```go
c := affinity.New(nil)                 // one still per shopper
c.Feed(envelope, events...)            // their events so far
profile := shop.Profile{
    Taste:   c.Distill(affinity.DefaultFade.Vector),
    Signals: c.Len(),
}

l := shop.Category(shop.PathWomensFashion, shop.Filters{}, shop.ByAffinity(profile))
// Sorting{By: shop.SortAffinity, Profile: profile}

l.Items    // dresses and trousers, best match for the profile first
l.Query()  // "sort=affinity"
```

Products are ranked by `catalog.Score` in their own category's weights, so a category
listing that mixes categories (a department, all products) still ranks on one scale.
Equal scores fall back to the item id, so the order is reproducible.

## Events

`shop.ViewItemList(l)` reports a category listing with the category, filters and sorting
that produced it. They reach the wire as their own fields, so aggregating over them is a
field lookup rather than string parsing. `taste_signals` is how many picks the ranking was
learned from, so a neutral ranking shows as 0:

```json
"params": {
  "item_list_id": "womens-fashion",
  "filter_occasion": "business",
  "sort_by": "affinity",
  "personalized": true,
  "taste_signals": 3,
  "result_count": 8,
  "items": [...]
}
```

`shop.SelectItem(l, item)` carries the list id of the category listing it was picked from;
`shop.ViewItem` and `shop.AddToCart` follow. Totals are computed from the line items,
never hardcoded. The items are `catalog.Item`, which is why the events are built with
`sesamy.NewEvent`: the stock `event.New*` constructors pin the item type to
`params.Item` (see [Events on the wire](./wire#catalog-item)).
