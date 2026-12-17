package service

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateAPIKeyMetadata(t *testing.T) {
	require.NoError(t, validateAPIKeyMetadata(strings.Repeat("密", 200), ""))
	require.ErrorIs(t, validateAPIKeyMetadata(strings.Repeat("密", 201), ""), ErrAPIKeyNoteTooLong)

	for _, color := range []string{"", "blue", "green", "purple", "orange", "pink", "slate", "red", "amber", "cyan", "teal", "indigo", "yellow", "#3b82f6", "#ABCDEF"} {
		require.NoError(t, validateAPIKeyMetadata("note", color), color)
	}

	for _, color := range []string{"black", "#12345", "#1234567", "#12345g", "rgb(0,0,0)"} {
		require.ErrorIs(t, validateAPIKeyMetadata("", color), ErrAPIKeyColorInvalid, color)
	}
}

func TestValidateUpdateAPIKeyRequestSkipsUnsetMetadata(t *testing.T) {
	note := strings.Repeat("密", 201)
	require.ErrorIs(t, validateUpdateAPIKeyRequest(UpdateAPIKeyRequest{Note: &note}), ErrAPIKeyNoteTooLong)

	color := "invalid"
	require.ErrorIs(t, validateUpdateAPIKeyRequest(UpdateAPIKeyRequest{Color: &color}), ErrAPIKeyColorInvalid)

	require.NoError(t, validateUpdateAPIKeyRequest(UpdateAPIKeyRequest{}))
}
