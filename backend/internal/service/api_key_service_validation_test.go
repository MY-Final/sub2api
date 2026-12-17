//go:build unit

package service

import (
	"math"
	"strings"
	"testing"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
)

func TestValidateCreateAPIKeyRequestNumericLimits(t *testing.T) {
	positiveExpiry := 1
	require.NoError(t, validateCreateAPIKeyRequest(CreateAPIKeyRequest{
		Quota: 1e100, RateLimit5h: 1e100, ExpiresInDays: &positiveExpiry,
	}))
	require.NoError(t, validateCreateAPIKeyRequest(CreateAPIKeyRequest{}))

	invalidExpiry := 0
	tests := []CreateAPIKeyRequest{
		{Quota: -1},
		{Quota: math.NaN()},
		{Quota: math.Inf(1)},
		{RateLimit5h: -1},
		{RateLimit1d: math.NaN()},
		{RateLimit7d: math.Inf(-1)},
		{ExpiresInDays: &invalidExpiry},
	}
	for _, req := range tests {
		require.Error(t, validateCreateAPIKeyRequest(req))
	}
}

func TestValidateUpdateAPIKeyRequestNumericLimits(t *testing.T) {
	zero, large, negative, nan, inf := 0.0, 1e100, -1.0, math.NaN(), math.Inf(1)
	require.NoError(t, validateUpdateAPIKeyRequest(UpdateAPIKeyRequest{Quota: &zero, RateLimit7d: &large}))

	for _, req := range []UpdateAPIKeyRequest{
		{Quota: &negative},
		{RateLimit5h: &nan},
		{RateLimit1d: &inf},
		{RateLimit7d: &negative},
	} {
		require.Error(t, validateUpdateAPIKeyRequest(req))
	}
}

func TestValidateAPIKeyUnicodeLengthLimits(t *testing.T) {
	name100 := strings.Repeat("密", 100)
	note200 := strings.Repeat("注", 200)
	require.NoError(t, validateCreateAPIKeyRequest(CreateAPIKeyRequest{Name: name100, Note: note200}))
	require.NoError(t, validateUpdateAPIKeyRequest(UpdateAPIKeyRequest{Name: &name100, Note: &note200}))

	name101 := strings.Repeat("密", 101)
	err := validateCreateAPIKeyRequest(CreateAPIKeyRequest{Name: name101})
	require.Error(t, err)
	require.Equal(t, "API_KEY_NAME_TOO_LONG", infraerrors.Reason(err))
	err = validateUpdateAPIKeyRequest(UpdateAPIKeyRequest{Name: &name101})
	require.Error(t, err)
	require.Equal(t, "API_KEY_NAME_TOO_LONG", infraerrors.Reason(err))

	note201 := strings.Repeat("注", 201)
	err = validateCreateAPIKeyRequest(CreateAPIKeyRequest{Name: "valid", Note: note201})
	require.Error(t, err)
	require.Equal(t, "API_KEY_NOTE_TOO_LONG", infraerrors.Reason(err))

	escapedWithinLimit := strings.Repeat("&", 20)
	require.NoError(t, validateCreateAPIKeyRequest(CreateAPIKeyRequest{Name: escapedWithinLimit}))
	escapedOverLimit := strings.Repeat("&", 21)
	err = validateCreateAPIKeyRequest(CreateAPIKeyRequest{Name: escapedOverLimit})
	require.Error(t, err)
	require.Equal(t, "API_KEY_NAME_TOO_LONG", infraerrors.Reason(err))
}
