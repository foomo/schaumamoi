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
// affinity still as the example — its cut, its infusers in order, its draw-off and its
// recipes — and one of Kate's visits traced through it request by request. The
// Distillery guide opens with it. What the affinity still reads back from traffic is the
// affinity still's own exhibit.
func TestExhibit(t *testing.T) {
	t.Parallel()

	third := journeys.History(journeys.Month(persona.Kate))[2]
	pipe, err := pipeline("Kate's third visit of her month, two weeks before BaseTime: the shop knows two visits of hers by then, and this one ends in the cart", third)
	require.NoError(t, err)

	require.NoError(t, docs.Exhibit("distillery", map[string]any{"Pipeline": pipe}, nil))

	t.Logf("wrote %s", filepath.Join(docs.Dir(), docs.FragmentDir, "distillery.md"))
}
