package service

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"time"
	"unicode"
)

const (
	EmailStatisticsDefaultDays = 14
	EmailStatisticsMaxDays     = 90
	emailStatPurposeLimit      = 32
	emailStatProviderLimit     = 16
	emailStatFallbackLabel     = "other"
	emailStatWriteTimeout      = 5 * time.Second
)

type EmailSendStat struct {
	Date      string `json:"date"`
	Purpose   string `json:"purpose"`
	Provider  string `json:"provider"`
	Delivered int64  `json:"delivered"`
	Failed    int64  `json:"failed"`
}

type EmailSendStatisticsRepository interface {
	Record(ctx context.Context, stat EmailSendStat) error
	ListRange(ctx context.Context, startDate, endDate string) ([]EmailSendStat, error)
}

type EmailStatTotals struct {
	Delivered int64 `json:"delivered"`
	Failed    int64 `json:"failed"`
}

type EmailStatRow struct {
	Date      string `json:"date,omitempty"`
	Purpose   string `json:"purpose"`
	Provider  string `json:"provider"`
	Delivered int64  `json:"delivered"`
	Failed    int64  `json:"failed"`
}

type EmailStatistics struct {
	Provider    string          `json:"provider"`
	ResendInUse bool            `json:"resend_in_use"`
	StartDate   string          `json:"start_date"`
	EndDate     string          `json:"end_date"`
	Month       EmailStatTotals `json:"month"`
	Today       EmailStatTotals `json:"today"`
	ResendMonth EmailStatTotals `json:"resend_month"`
	ResendToday EmailStatTotals `json:"resend_today"`
	Purposes    []EmailStatRow  `json:"purposes"`
	Daily       []EmailStatRow  `json:"daily"`
}

func normalizeEmailStatLabel(value string, limit int) string {
	trimmed := strings.ToLower(strings.TrimSpace(value))
	if trimmed == "" || len(trimmed) > limit {
		return emailStatFallbackLabel
	}
	for _, r := range trimmed {
		if unicode.IsControl(r) {
			return emailStatFallbackLabel
		}
	}
	return trimmed
}

func (s *EmailService) recordEmailSend(ctx context.Context, purpose, provider string, delivered bool) {
	if s == nil || s.statisticsRepo == nil {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	stat := EmailSendStat{
		Date:     s.currentTime().Format("2006-01-02"),
		Purpose:  normalizeEmailStatLabel(purpose, emailStatPurposeLimit),
		Provider: normalizeEmailStatLabel(provider, emailStatProviderLimit),
	}
	if delivered {
		stat.Delivered = 1
	} else {
		stat.Failed = 1
	}
	writeContext, cancel := context.WithTimeout(context.WithoutCancel(ctx), emailStatWriteTimeout)
	defer cancel()
	if err := s.statisticsRepo.Record(writeContext, stat); err != nil {
		slog.Warn(
			"failed to record email send statistics",
			"purpose", stat.Purpose,
			"provider", stat.Provider,
			"error", err,
		)
	}
}

func (s *EmailService) resendDeliveredCounts(ctx context.Context) (today int64, month int64) {
	if s == nil || s.statisticsRepo == nil {
		return 0, 0
	}
	now := s.currentTime()
	todayDate := now.Format("2006-01-02")
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")
	rows, err := s.statisticsRepo.ListRange(ctx, monthStart, todayDate)
	if err != nil {
		slog.Warn("failed to read Resend quota usage", "error", err)
		return 0, 0
	}
	for _, row := range rows {
		if row.Provider != EmailProviderResend {
			continue
		}
		month += row.Delivered
		if row.Date == todayDate {
			today += row.Delivered
		}
	}
	return today, month
}

func (s *EmailService) GetEmailStatistics(ctx context.Context, days int) (EmailStatistics, error) {
	if days <= 0 {
		days = EmailStatisticsDefaultDays
	}
	if days > EmailStatisticsMaxDays {
		days = EmailStatisticsMaxDays
	}
	now := s.currentTime()
	endDate := now.Format("2006-01-02")
	windowStart := now.AddDate(0, 0, 1-days).Format("2006-01-02")
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")
	startDate := windowStart
	if monthStart < startDate {
		startDate = monthStart
	}

	routing, err := s.loadEmailPurposeRouting(ctx)
	if err != nil {
		slog.Warn("failed to load email purpose routing for statistics", "error", err)
		routing, _ = normalizeEmailPurposeRouting(EmailPurposeRouting{})
	}
	stats := EmailStatistics{
		Provider:    routing.Global,
		ResendInUse: routing.Global == EmailProviderResend,
		StartDate:   windowStart,
		EndDate:     endDate,
		Purposes:    make([]EmailStatRow, 0),
		Daily:       make([]EmailStatRow, 0),
	}
	for _, provider := range routing.Purposes {
		if provider == EmailProviderResend {
			stats.ResendInUse = true
			break
		}
	}

	if s.statisticsRepo == nil {
		return stats, nil
	}
	rows, err := s.statisticsRepo.ListRange(ctx, startDate, endDate)
	if err != nil {
		return EmailStatistics{}, fmt.Errorf("list email send statistics: %w", err)
	}

	purposeIndex := make(map[[2]string]int, len(rows))
	for _, row := range rows {
		if row.Date >= monthStart {
			stats.Month.Delivered += row.Delivered
			stats.Month.Failed += row.Failed
			if row.Provider == EmailProviderResend {
				stats.ResendMonth.Delivered += row.Delivered
				stats.ResendMonth.Failed += row.Failed
			}
			key := [2]string{row.Purpose, row.Provider}
			index, ok := purposeIndex[key]
			if !ok {
				index = len(stats.Purposes)
				purposeIndex[key] = index
				stats.Purposes = append(stats.Purposes, EmailStatRow{
					Purpose:  row.Purpose,
					Provider: row.Provider,
				})
			}
			stats.Purposes[index].Delivered += row.Delivered
			stats.Purposes[index].Failed += row.Failed
		}
		if row.Date == endDate {
			stats.Today.Delivered += row.Delivered
			stats.Today.Failed += row.Failed
			if row.Provider == EmailProviderResend {
				stats.ResendToday.Delivered += row.Delivered
				stats.ResendToday.Failed += row.Failed
			}
		}
		if row.Date >= windowStart {
			stats.Daily = append(stats.Daily, EmailStatRow{
				Date:      row.Date,
				Purpose:   row.Purpose,
				Provider:  row.Provider,
				Delivered: row.Delivered,
				Failed:    row.Failed,
			})
		}
	}

	sort.SliceStable(stats.Purposes, func(i, j int) bool {
		if stats.Purposes[i].Delivered != stats.Purposes[j].Delivered {
			return stats.Purposes[i].Delivered > stats.Purposes[j].Delivered
		}
		if stats.Purposes[i].Purpose != stats.Purposes[j].Purpose {
			return stats.Purposes[i].Purpose < stats.Purposes[j].Purpose
		}
		return stats.Purposes[i].Provider < stats.Purposes[j].Provider
	})
	sort.SliceStable(stats.Daily, func(i, j int) bool {
		if stats.Daily[i].Date != stats.Daily[j].Date {
			return stats.Daily[i].Date < stats.Daily[j].Date
		}
		if stats.Daily[i].Purpose != stats.Daily[j].Purpose {
			return stats.Daily[i].Purpose < stats.Daily[j].Purpose
		}
		return stats.Daily[i].Provider < stats.Daily[j].Provider
	})
	return stats, nil
}
