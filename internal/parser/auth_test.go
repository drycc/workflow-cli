package parser

import (
	"testing"

	"github.com/drycc/workflow-cli/internal/commands"
	"github.com/stretchr/testify/assert"
)

func TestAuthLoginAcceptsControllerWithoutPasswordFlags(t *testing.T) {
	cmd := authLogin(&commands.DryccCmd{})
	assert.NoError(t, cmd.ParseFlags(nil))
	assert.NoError(t, cmd.ValidateArgs([]string{"https://drycc.local3.dryccapp.com/"}))
	assert.NoError(t, cmd.ValidateRequiredFlags())
	assert.NotNil(t, cmd.Flags().Lookup("ca-cert"))
	assert.Contains(t, cmd.Example, "https://")

	for _, name := range []string{"username", "password"} {
		assert.Nil(t, cmd.Flags().Lookup(name), "unexpected --%s flag", name)
	}
	assert.Nil(t, cmd.Flags().ShorthandLookup("u"))
	assert.Nil(t, cmd.Flags().ShorthandLookup("p"))
}
