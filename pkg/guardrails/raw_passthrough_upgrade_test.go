package guardrails

import (
	"testing"

	"github.com/maximhq/bifrost/core/schemas"
	"github.com/stretchr/testify/require"
)

func TestCG28DisableRawPassthroughUpgrade(t *testing.T) {
	ctx := schemas.NewBifrostContext(t.Context(), schemas.NoDeadline)
	for _, key := range []schemas.BifrostContextKey{
		schemas.BifrostContextKeyUseRawRequestBody,
		schemas.BifrostContextKeySendBackRawResponse,
		schemas.BifrostContextKeyPassthroughOverridesPresent,
	} {
		ctx.SetValue(key, true)
	}
	ctx.SetValue(schemas.BifrostContextKeyRawRequestBodyTextRewriter,
		schemas.RawRequestBodyTextRewriter(func(body []byte, _ map[string]string) ([]byte, error) {
			return body, nil
		}))
	ctx.SetValue(schemas.BifrostContextKeyURLPath, "/native-path")
	disableRawPassthrough(ctx)
	for _, key := range []schemas.BifrostContextKey{
		schemas.BifrostContextKeyUseRawRequestBody,
		schemas.BifrostContextKeySendBackRawResponse,
		schemas.BifrostContextKeyPassthroughOverridesPresent,
	} {
		require.Equal(t, false, ctx.Value(key))
	}
	require.Nil(t, ctx.Value(schemas.BifrostContextKeyRawRequestBodyTextRewriter))
	require.Nil(t, ctx.Value(schemas.BifrostContextKeyURLPath))
}
