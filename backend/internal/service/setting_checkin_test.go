package service

import (
	"math"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestCheckinSettingsRoundTrip(t *testing.T) {
	settingsService := &SettingService{cfg: &config.Config{}}
	settings := settingsService.parseSettings(nil)
	require.Equal(t, CheckinSettings{TurnstileEnabled: true, MinAmount: 0.002, MaxAmount: 0.02}, settings.Checkin)
	for _, checkin := range []CheckinSettings{
		settings.Checkin,
		{Enabled: true, MinAmount: 0, MaxAmount: 0},
		{Enabled: true, MinAmount: 0.00000001, MaxAmount: 0.00000001},
		{Enabled: true, TurnstileEnabled: true, MinAmount: 999_999.99999999, MaxAmount: 1_000_000},
	} {
		settings.Checkin = checkin
		values, err := settingsService.buildSystemSettingsUpdates(t.Context(), settings)
		require.NoError(t, err)
		require.Equal(t, checkin, settingsService.parseSettings(values).Checkin)
	}
}

func TestCheckinSettingsRejectInvalidRewards(t *testing.T) {
	settingsService := &SettingService{cfg: &config.Config{}}
	settings := settingsService.parseSettings(nil)
	for _, checkin := range []CheckinSettings{
		{MinAmount: -0.01},
		{MinAmount: 1, MaxAmount: 0.99},
		{MaxAmount: 1_000_000.00000001},
		{MaxAmount: 0.000000001},
		{MinAmount: math.NaN()},
		{MaxAmount: math.Inf(1)},
	} {
		settings.Checkin = checkin
		_, err := settingsService.buildSystemSettingsUpdates(t.Context(), settings)
		require.ErrorContains(t, err, "INVALID_CHECKIN_AMOUNT")
	}
}
