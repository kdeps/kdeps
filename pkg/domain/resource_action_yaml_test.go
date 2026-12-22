package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// An expression step keeps its text through YAML. The scan that finds which
// steps share a key reads a resource this way.
func TestActionConfig_YAMLRoundTrip(t *testing.T) {
	in := []domain.ActionConfig{{Expr: "set('x', 1)"}, {Exec: &domain.ExecConfig{Command: "ls"}}}
	raw, err := yaml.Marshal(in)
	require.NoError(t, err)
	var out []domain.ActionConfig
	require.NoError(t, yaml.Unmarshal(raw, &out))
	assert.Equal(t, in, out)
}
