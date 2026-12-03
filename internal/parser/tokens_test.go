package parser

import (
	"testing"

	"github.com/drycc/workflow-cli/internal/commands"
	"github.com/stretchr/testify/assert"
)

func TestTokensAddAcceptsAliasWithoutPasswordFlags(t *testing.T) {
	t.Parallel()

	cmd := tokensAddCommand(&commands.DryccCmd{})
	assert.NoError(t, cmd.ParseFlags(nil))
	assert.NoError(t, cmd.ValidateArgs([]string{"mytoken"}))
	assert.NoError(t, cmd.ValidateRequiredFlags())

	for _, name := range []string{"username", "password"} {
		assert.Nil(t, cmd.Flags().Lookup(name), "unexpected --%s flag", name)
	}
	assert.Nil(t, cmd.Flags().ShorthandLookup("u"))
	assert.Nil(t, cmd.Flags().ShorthandLookup("p"))
}
