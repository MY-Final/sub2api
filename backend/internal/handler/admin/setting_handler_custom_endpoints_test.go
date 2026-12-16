//go:build unit

package admin

import (
	"net/http"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/stretchr/testify/require"
)

func TestUpdateSettingsStoresCustomEndpointsAsJSONArray(t *testing.T) {
	h, repo := newStepUpSwitchTestHandler(t, map[string]string{
		service.SettingKeyCustomEndpoints: `[{"name":"old","endpoint":"https://old.example.com","description":"old"}]`,
	})

	rec := doUpdateSettings(t, h, map[string]any{
		"custom_endpoints": []map[string]any{
			{"name": "默认线路", "endpoint": "https://api.example.com/v1", "description": "图片生成请使用专用端点"},
			{"name": "备用线路", "endpoint": "https://backup.example.com/v1", "description": ""},
		},
	}, nil)

	require.Equal(t, http.StatusOK, rec.Code)
	stored := repo.values[service.SettingKeyCustomEndpoints]
	require.JSONEq(t, `[{"name":"默认线路","endpoint":"https://api.example.com/v1","description":"图片生成请使用专用端点"},{"name":"备用线路","endpoint":"https://backup.example.com/v1","description":""}]`, stored)
	require.Equal(t, []dto.CustomEndpoint{
		{Name: "默认线路", Endpoint: "https://api.example.com/v1", Description: "图片生成请使用专用端点"},
		{Name: "备用线路", Endpoint: "https://backup.example.com/v1", Description: ""},
	}, dto.ParseCustomEndpoints(stored))
}

func TestUpdateSettingsKeepsCustomEndpointsWhenOmittedAndRejectsInvalidURL(t *testing.T) {
	stored := `[{"name":"old","endpoint":"https://old.example.com","description":"old"}]`
	h, repo := newStepUpSwitchTestHandler(t, map[string]string{
		service.SettingKeyCustomEndpoints: stored,
	})

	rec := doUpdateSettings(t, h, map[string]any{"site_name": "Example Gateway"}, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, stored, repo.values[service.SettingKeyCustomEndpoints])

	rec = doUpdateSettings(t, h, map[string]any{
		"custom_endpoints": []map[string]any{
			{"name": "invalid", "endpoint": "/v1", "description": ""},
		},
	}, nil)
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Contains(t, rec.Body.String(), "absolute http(s) URL")
	require.Equal(t, stored, repo.values[service.SettingKeyCustomEndpoints])
}
