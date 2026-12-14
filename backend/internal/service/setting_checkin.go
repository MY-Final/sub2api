package service

import (
	"context"
	"math"
	"strconv"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const (
	SettingKeyCheckinEnabled          = "checkin_enabled"
	SettingKeyCheckinTurnstileEnabled = "checkin_turnstile_enabled"
	SettingKeyCheckinMinAmount        = "checkin_min_amount"
	SettingKeyCheckinMaxAmount        = "checkin_max_amount"
)

type CheckinSettings struct {
	Enabled          bool    `json:"checkin_enabled"`
	TurnstileEnabled bool    `json:"checkin_turnstile_enabled"`
	MinAmount        float64 `json:"checkin_min_amount"`
	MaxAmount        float64 `json:"checkin_max_amount"`
}

func defaultCheckinSettings() CheckinSettings {
	return CheckinSettings{TurnstileEnabled: true, MinAmount: 0.002, MaxAmount: 0.02}
}

func LoadCheckinSettings(ctx context.Context, repo SettingRepository) (CheckinSettings, error) {
	values, err := repo.GetMultiple(ctx, []string{
		SettingKeyCheckinEnabled, SettingKeyCheckinTurnstileEnabled,
		SettingKeyCheckinMinAmount, SettingKeyCheckinMaxAmount,
	})
	if err != nil {
		return CheckinSettings{}, err
	}
	return parseCheckinSettings(values), nil
}

func parseCheckinSettings(values map[string]string) CheckinSettings {
	settings := defaultCheckinSettings()
	settings.Enabled = values[SettingKeyCheckinEnabled] == "true"
	settings.TurnstileEnabled = values[SettingKeyCheckinTurnstileEnabled] != "false"
	for key, amount := range map[string]*float64{
		SettingKeyCheckinMinAmount: &settings.MinAmount,
		SettingKeyCheckinMaxAmount: &settings.MaxAmount,
	} {
		if raw, exists := values[key]; exists {
			value, err := strconv.ParseFloat(raw, 64)
			if err != nil {
				return defaultCheckinSettings()
			}
			*amount = value
		}
	}
	if settings.validate() != nil {
		return defaultCheckinSettings()
	}
	return settings
}

func (settings CheckinSettings) validate() error {
	for _, amount := range []float64{settings.MinAmount, settings.MaxAmount} {
		if amount < 0 || amount > 1_000_000 || math.Round(amount*1e8)/1e8 != amount {
			return infraerrors.BadRequest("INVALID_CHECKIN_AMOUNT", "Check-in rewards must be between 0 and 1000000 USD with up to 8 decimal places")
		}
	}
	if settings.MaxAmount < settings.MinAmount {
		return infraerrors.BadRequest("INVALID_CHECKIN_AMOUNT", "Maximum check-in reward must be at least the minimum reward")
	}
	return nil
}

func (settings CheckinSettings) writeTo(values map[string]string) {
	values[SettingKeyCheckinEnabled] = strconv.FormatBool(settings.Enabled)
	values[SettingKeyCheckinTurnstileEnabled] = strconv.FormatBool(settings.TurnstileEnabled)
	values[SettingKeyCheckinMinAmount] = strconv.FormatFloat(settings.MinAmount, 'f', -1, 64)
	values[SettingKeyCheckinMaxAmount] = strconv.FormatFloat(settings.MaxAmount, 'f', -1, 64)
}
