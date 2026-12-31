package tables_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/tables"
)

func TestAccuracy(t *testing.T) {
	row := func(label, choice any) any { return map[string]any{"label": label, "choice": choice} }
	got, err := tables.Accuracy([]any{
		row("bug", "Bug "), row("bug", "billing"), row("bug", "question"), row("bug", "question"),
		row("billing", "billing"), row("billing", nil),
	}, "label", "choice")
	require.NoError(t, err)
	assert.Equal(t, 2, got["right"])
	assert.Equal(t, 6, got["total"])
	assert.InDelta(t, 0.33, got["share"], 0)
	assert.Equal(t, []any{
		map[string]any{"label": "bug", "count": 4, "right": 1, "share": 0.25, "given": 1},
		map[string]any{"label": "billing", "count": 2, "right": 1, "share": 0.5, "given": 2},
		map[string]any{"label": "question", "count": 0, "right": 0, "share": 0.0, "given": 2},
		map[string]any{"label": "", "count": 0, "right": 0, "share": 0.0, "given": 1},
	}, got["labels"])
	assert.Equal(t, []any{
		map[string]any{"expected": "bug", "given": "question", "count": 2},
		map[string]any{"expected": "billing", "given": "", "count": 1},
		map[string]any{"expected": "bug", "given": "billing", "count": 1},
	}, got["mistakes"])
	assert.Len(t, got["wrong"], 4)

	none, err := tables.Accuracy(nil, "label", "choice")
	require.NoError(t, err)
	assert.Equal(t, 0, none["total"])
	assert.InDelta(t, 0, none["share"], 0)

	_, err = tables.Accuracy([]any{"text"}, "label", "choice")
	require.Error(t, err)
	_, err = tables.Accuracy([]any{row("a", "a")}, "lable", "choice")
	require.ErrorContains(t, err, "lable")
}
