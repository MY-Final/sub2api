package dto

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestAPIKeyFromService_MapsMetadata(t *testing.T) {
	out := APIKeyFromService(&service.APIKey{
		ID:     1,
		UserID: 2,
		Key:    "sk-metadata",
		Name:   "Metadata",
		Note:   "production",
		Color:  "blue",
	})

	require.NotNil(t, out)
	require.Equal(t, "production", out.Note)
	require.Equal(t, "blue", out.Color)
}
