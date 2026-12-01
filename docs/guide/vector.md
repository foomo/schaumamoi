# Affinity vector

The vector the shop ranks with is `affinity.Fade.Vector`, distilled from the shopper's
choices (selections, views and carts; category listings never get past the cut).
Recency is counted in events, not time: a shopper who comes back after three weeks is
not a stranger. Two rules, applied in event order:

- every event fades everything before it by a factor (0.95: about 60% of the vector
  survives a visit);
- a strong change of intent forgets faster. When the last 3 choices point clearly away
  from the rest of the vector (cosine below 0.5, over the dimensions both name), the
  rest collapses to a fifth. Moving into a new category's own dimensions (clothes to
  cushions) is no change of intent and never triggers it.

The still holds only the newest 1000 choices (`affinity.DefaultKeep`), far more than the
mock data reach: older ones are [drawn off](/guide/distillery#drawing-off) after every
feed.

`TestIntentPicksUpQuickly` checks this on long histories (a visit every two days, the
intent changing every six visits, every direction of change between the personas):

- **Strong change** to a taste that doesn't overlap the old one: the still reads it on
  the first visit, and the shop serves it by the second.
- **Gentle change** between overlapping tastes (Mira and Lena are both minimal and
  modern): the vector only fades into it, within three or four visits.

With the per-event fade alone, strong changes take as long as gentle ones. With no fade
at all, which was the shop's old behaviour, the shop stops following new intents once
the history is long enough. The [affinity still exhibit](/exhibits/affinity#follows) charts the
fade and every collapse choice by choice, and [Changing intent](/exhibits/affinity#intent)
shows the test's histories visit by visit.

