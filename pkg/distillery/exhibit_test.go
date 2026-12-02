package distillery_test

import (
	"path/filepath"
	"testing"

	"github.com/foomo/schaumamoi/pkg/internal/docs"
	"github.com/foomo/schaumamoi/pkg/internal/mock/journeys"
	"github.com/foomo/schaumamoi/pkg/internal/mock/persona"
	"github.com/stretchr/testify/require"
)

// TestExhibit writes the distillery exhibit: how a still works, step by step, with the
// affinity still as the example — its setup read off the code, one of Kate's visits traced
// through it request by request, and what it distills from that visit and from her month.
// The Distillery guide shows it.
func TestExhibit(t *testing.T) {
	t.Parallel()

	third := journeys.History(journeys.Month(persona.Kate))[2]
	pipe, err := pipeline("Kate's third visit of her month, two weeks before BaseTime: the shop knows two visits of hers by then, and this one ends in the cart", third)
	require.NoError(t, err)

	// what the page says of it: one visit is enough to read as Kate, and so is her month
	require.Equal(t, persona.Kate.Name, pipe.VisitTaste.Reads.Name)
	require.Equal(t, persona.Kate.Name, pipe.MonthTaste.Reads.Name)
	require.Greater(t, pipe.MonthChoices, pipe.VisitChoices)

	require.NoError(t, docs.Exhibit("distillery", map[string]any{"Pipeline": pipe}, nil))

	t.Logf("wrote %s", filepath.Join(docs.Dir(), docs.FragmentDir, "distillery.md"))
}
