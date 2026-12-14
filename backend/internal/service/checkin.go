package service

import (
	"context"
	"crypto/rand"
	"math/big"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/shopspring/decimal"
)

var (
	ErrCheckinDisabled  = infraerrors.Forbidden("CHECKIN_DISABLED", "daily check-in is disabled")
	ErrAlreadyCheckedIn = infraerrors.Conflict("ALREADY_CHECKED_IN", "already checked in today")
	checkinLocation     = time.FixedZone("UTC+8", 8*60*60)
)

type CheckinRecord struct {
	Date   string  `json:"checkin_date"`
	Amount float64 `json:"amount"`
}

type CheckinStats struct {
	Today          string          `json:"today"`
	CheckedInToday bool            `json:"checked_in_today"`
	CurrentStreak  int             `json:"current_streak"`
	TotalCheckins  int             `json:"total_checkins"`
	TotalAmount    float64         `json:"total_amount"`
	CheckinCount   int             `json:"checkin_count"`
	Records        []CheckinRecord `json:"records"`
}

type CheckinStatus struct {
	Enabled   bool          `json:"enabled"`
	MinAmount float64       `json:"min_amount"`
	MaxAmount float64       `json:"max_amount"`
	Stats     *CheckinStats `json:"stats,omitempty"`
}

type CheckinRepository interface {
	CheckinStats(context.Context, int64, string, string) (*CheckinStats, error)
	RecordCheckin(context.Context, int64, CheckinRecord) error
}

func (s *UserService) GetCheckinStatus(ctx context.Context, userID int64, month string) (*CheckinStatus, error) {
	settings, err := LoadCheckinSettings(ctx, s.settingRepo)
	if err != nil {
		return nil, err
	}
	if !settings.Enabled {
		return &CheckinStatus{}, nil
	}
	today := time.Now().In(checkinLocation)
	if month == "" {
		month = today.Format("2006-01")
	}
	start, err := time.Parse("2006-01", month)
	if err != nil || start.Year() < 1 {
		return nil, infraerrors.BadRequest("INVALID_CHECKIN_MONTH", "month must be YYYY-MM")
	}
	repo, ok := s.userRepo.(CheckinRepository)
	if !ok {
		return nil, ErrServiceUnavailable
	}
	stats, err := repo.CheckinStats(ctx, userID, today.Format(time.DateOnly), start.Format(time.DateOnly))
	if err != nil {
		return nil, err
	}
	return &CheckinStatus{Enabled: true, MinAmount: settings.MinAmount, MaxAmount: settings.MaxAmount, Stats: stats}, nil
}

func (s *UserService) Checkin(ctx context.Context, userID int64, verifyCaptcha func() error) (*CheckinRecord, error) {
	settings, err := LoadCheckinSettings(ctx, s.settingRepo)
	if err != nil {
		return nil, err
	}
	if !settings.Enabled {
		return nil, ErrCheckinDisabled
	}
	if settings.TurnstileEnabled {
		if err := verifyCaptcha(); err != nil {
			return nil, err
		}
	}
	repo, ok := s.userRepo.(CheckinRepository)
	if !ok {
		return nil, ErrServiceUnavailable
	}
	minimum := decimal.NewFromFloat(settings.MinAmount).Shift(8).IntPart()
	maximum := decimal.NewFromFloat(settings.MaxAmount).Shift(8).IntPart()
	if minimum < 0 || maximum < minimum {
		return nil, ErrServiceUnavailable
	}
	offset, err := rand.Int(rand.Reader, big.NewInt(maximum-minimum+1))
	if err != nil {
		return nil, err
	}
	record := CheckinRecord{
		Date:   time.Now().In(checkinLocation).Format(time.DateOnly),
		Amount: decimal.New(minimum+offset.Int64(), -8).InexactFloat64(),
	}
	if err := repo.RecordCheckin(ctx, userID, record); err != nil {
		return nil, err
	}
	s.invalidateBalanceCaches(context.WithoutCancel(ctx), userID)
	return &record, nil
}
