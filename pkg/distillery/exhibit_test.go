package distillery_test

import (
	"path/filepath"
	"testing"

	"github.com/foomo/schaumamoi/pkg/internal/docs"
	"github.com/foomo/schaumamoi/pkg/internal/mock/catalog"
	"github.com/foomo/schaumamoi/pkg/internal/mock/journeys"
	"github.com/foomo/schaumamoi/pkg/internal/mock/persona"
	"github.com/stretchr/testify/require"
)

// TestExhibit writes the distillery exhibit: how a still works, step by step, shown with two
// stills side by side — the affinity still and the popularity still — their setup read off
// the code, one of Kate's visits traced through both request by request, and what each
// distills from it and from a month. The Distillery guide shows it.
func TestExhibit(t *testing.T) {
	t.Parallel()

	third := journeys.History(journeys.Month(persona.Kate))[2]
	pipe, err := pipeline("Kate's third visit of her month, two weeks before BaseTime: the shop knows two visits of hers by then, and this one ends in the cart", third)
	require.NoError(t, err)

	// what the page says of it: both of Kate's readings are Kate, and the shop's month ranks
	// every persona's favourite near the top
	require.Equal(t, persona.Kate.Name, pipe.VisitTaste.Reads.Name)
	require.Equal(t, persona.Kate.Name, pipe.MonthTaste.Reads.Name)

	var near []string
	for _, r := range pipe.MonthPopular {
		near = append(near, r.Item.ItemID)
	}

	for _, who := range persona.All() {
		require.Contains(t, near, who.TopMatch(catalog.All()).ItemID, "%s's favourite is near the top", who.Name)
	}

	require.NoError(t, docs.Exhibit("distillery", map[string]any{"Pipeline": pipe}, nil))

	t.Logf("wrote %s", filepath.Join(docs.Dir(), docs.FragmentDir, "distillery.md"))
}
