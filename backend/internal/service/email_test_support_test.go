package service

import (
	"context"
	"sort"
	"sync"
	"time"
)

type emailTestSettingRepo struct {
	mu     sync.RWMutex
	values map[string]string
}

func newEmailTestSettingRepo(values map[string]string) *emailTestSettingRepo {
	copied := make(map[string]string, len(values))
	for key, value := range values {
		copied[key] = value
	}
	return &emailTestSettingRepo{values: copied}
}

func (r *emailTestSettingRepo) Get(_ context.Context, key string) (*Setting, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	value, ok := r.values[key]
	if !ok {
		return nil, ErrSettingNotFound
	}
	return &Setting{Key: key, Value: value}, nil
}

func (r *emailTestSettingRepo) GetValue(ctx context.Context, key string) (string, error) {
	setting, err := r.Get(ctx, key)
	if err != nil {
		return "", err
	}
	return setting.Value, nil
}

func (r *emailTestSettingRepo) Set(_ context.Context, key, value string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.values[key] = value
	return nil
}

func (r *emailTestSettingRepo) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make(map[string]string, len(keys))
	for _, key := range keys {
		if value, ok := r.values[key]; ok {
			result[key] = value
		}
	}
	return result, nil
}

func (r *emailTestSettingRepo) SetMultiple(_ context.Context, settings map[string]string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for key, value := range settings {
		r.values[key] = value
	}
	return nil
}

func (r *emailTestSettingRepo) GetAll(_ context.Context) (map[string]string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make(map[string]string, len(r.values))
	for key, value := range r.values {
		result[key] = value
	}
	return result, nil
}

func (r *emailTestSettingRepo) Delete(_ context.Context, key string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.values[key]; !ok {
		return ErrSettingNotFound
	}
	delete(r.values, key)
	return nil
}

type emailTestStatsRepo struct {
	mu        sync.Mutex
	rows      map[[3]string]EmailSendStat
	recordErr error
	listErr   error
}

func newEmailTestStatsRepo() *emailTestStatsRepo {
	return &emailTestStatsRepo{rows: make(map[[3]string]EmailSendStat)}
}

func (r *emailTestStatsRepo) Record(_ context.Context, stat EmailSendStat) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.recordErr != nil {
		return r.recordErr
	}
	key := [3]string{stat.Date, stat.Purpose, stat.Provider}
	current := r.rows[key]
	current.Date = stat.Date
	current.Purpose = stat.Purpose
	current.Provider = stat.Provider
	current.Delivered += stat.Delivered
	current.Failed += stat.Failed
	r.rows[key] = current
	return nil
}

func (r *emailTestStatsRepo) ListRange(_ context.Context, startDate, endDate string) ([]EmailSendStat, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.listErr != nil {
		return nil, r.listErr
	}
	result := make([]EmailSendStat, 0, len(r.rows))
	for _, row := range r.rows {
		if row.Date < startDate || row.Date > endDate {
			continue
		}
		result = append(result, row)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Date != result[j].Date {
			return result[i].Date < result[j].Date
		}
		if result[i].Purpose != result[j].Purpose {
			return result[i].Purpose < result[j].Purpose
		}
		return result[i].Provider < result[j].Provider
	})
	return result, nil
}

func (r *emailTestStatsRepo) seed(stat EmailSendStat) {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := [3]string{stat.Date, stat.Purpose, stat.Provider}
	current := r.rows[key]
	current.Date = stat.Date
	current.Purpose = stat.Purpose
	current.Provider = stat.Provider
	current.Delivered += stat.Delivered
	current.Failed += stat.Failed
	r.rows[key] = current
}

func (r *emailTestStatsRepo) find(date, purpose, provider string) (EmailSendStat, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	row, ok := r.rows[[3]string{date, purpose, provider}]
	return row, ok
}

type emailTestSMTPCall struct {
	Config  *SMTPConfig
	To      string
	Subject string
	Body    string
}

type emailTestSMTPMailer struct {
	mu    sync.Mutex
	calls []emailTestSMTPCall
	err   error
}

func (m *emailTestSMTPMailer) Send(_ context.Context, config *SMTPConfig, to, subject, body string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls = append(m.calls, emailTestSMTPCall{Config: config, To: to, Subject: subject, Body: body})
	return m.err
}

func (m *emailTestSMTPMailer) count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.calls)
}

func (m *emailTestSMTPMailer) last() (emailTestSMTPCall, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.calls) == 0 {
		return emailTestSMTPCall{}, false
	}
	return m.calls[len(m.calls)-1], true
}

type emailTestResendCall struct {
	Config  ResendConfig
	To      string
	Subject string
	Body    string
}

type emailTestResendClient struct {
	mu    sync.Mutex
	calls []emailTestResendCall
	err   error
}

func (c *emailTestResendClient) Send(_ context.Context, config ResendConfig, to, subject, body string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.calls = append(c.calls, emailTestResendCall{Config: config, To: to, Subject: subject, Body: body})
	return c.err
}

func (c *emailTestResendClient) count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.calls)
}

func (c *emailTestResendClient) last() (emailTestResendCall, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.calls) == 0 {
		return emailTestResendCall{}, false
	}
	return c.calls[len(c.calls)-1], true
}

type emailTestFixture struct {
	service      *EmailService
	settings     *emailTestSettingRepo
	stats        *emailTestStatsRepo
	smtp         *emailTestSMTPMailer
	resend       *emailTestResendClient
	currentTime  time.Time
	settingsData map[string]string
}

func newEmailTestFixture(settings map[string]string) *emailTestFixture {
	merged := map[string]string{
		SettingKeySiteName:     "Sub2API",
		SettingKeySMTPHost:     "smtp.example.test",
		SettingKeySMTPPort:     "587",
		SettingKeySMTPFrom:     "noreply@example.test",
		SettingKeySMTPFromName: "Sub2API",
		SettingKeySMTPUseTLS:   "false",
	}
	for key, value := range settings {
		if value == "-" {
			delete(merged, key)
			continue
		}
		merged[key] = value
	}
	repo := newEmailTestSettingRepo(merged)
	stats := newEmailTestStatsRepo()
	smtpMailer := &emailTestSMTPMailer{}
	resendClient := &emailTestResendClient{}
	svc := NewEmailService(repo, nil)
	svc.SetEmailSendStatisticsRepository(stats)
	svc.SetSMTPMailer(smtpMailer)
	svc.SetResendClient(resendClient)
	fixedNow := time.Date(2026, 12, 16, 10, 30, 0, 0, time.FixedZone("UTC+8", 8*3600))
	svc.now = func() time.Time { return fixedNow }
	return &emailTestFixture{
		service:      svc,
		settings:     repo,
		stats:        stats,
		smtp:         smtpMailer,
		resend:       resendClient,
		currentTime:  fixedNow,
		settingsData: merged,
	}
}
