package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
)

func ticketTestConfigJSON(t *testing.T, config domain.TicketStorageConfig) string {
	t.Helper()
	encoded, err := json.Marshal(config)
	if err != nil {
		t.Fatalf("marshal storage config: %v", err)
	}
	return string(encoded)
}

func ticketTestReadyConfig() domain.TicketStorageConfig {
	return domain.TicketStorageConfig{
		Enabled:         true,
		Endpoint:        ticketTestR2Endpoint,
		Bucket:          ticketTestR2Bucket,
		Region:          "auto",
		AccessKeyID:     "initial-access-key",
		SecretAccessKey: "initial-secret-key",
		RetentionDays:   30,
	}
}

func TestTicketStorageSettingsUpdateAndEndpointLock(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	settings := newTicketTestSettings(map[string]string{
		TicketSettingKeyEnabled:       "false",
		TicketSettingKeyNotifyEmails:  "",
		TicketSettingKeyStorageConfig: ticketTestConfigJSON(t, domain.DefaultTicketStorageConfig()),
	})
	repo := newTicketTestStorageRepo()
	backend := newTicketTestStorageBackend()
	storageService := NewTicketStorageService(repo, settings, backend)

	ticketEnabled := true
	notifyEmails := "alpha@example.com; beta@example.com"
	enabled := true
	retention := 7
	updated, err := storageService.UpdateSettings(ctx, TicketSettingsUpdate{
		TicketEnabled: &ticketEnabled,
		NotifyEmails:  &notifyEmails,
		Storage: &TicketStorageConfigUpdate{
			Enabled:         &enabled,
			Endpoint:        ticketStringPointer(ticketTestR2Endpoint),
			Bucket:          ticketStringPointer(ticketTestR2Bucket),
			AccessKeyID:     ticketStringPointer("rotated-access-key"),
			SecretAccessKey: ticketStringPointer("rotated-secret-key"),
			RetentionDays:   &retention,
		},
	})
	if err != nil {
		t.Fatalf("update settings failed: %v", err)
	}
	if !updated.TicketEnabled || !updated.Enabled || !updated.CredentialsConfigured {
		t.Fatalf("unexpected settings view: %+v", updated)
	}
	if updated.NotifyEmails != "alpha@example.com;beta@example.com" {
		t.Fatalf("notify emails = %q", updated.NotifyEmails)
	}
	if updated.RetentionDays != 7 {
		t.Fatalf("retention days = %d", updated.RetentionDays)
	}
	if backend.invalidated != 1 {
		t.Fatalf("storage cache invalidations = %d", backend.invalidated)
	}
	encodedView, err := json.Marshal(updated)
	if err != nil {
		t.Fatalf("marshal view: %v", err)
	}
	if strings.Contains(string(encodedView), "rotated-access-key") ||
		strings.Contains(string(encodedView), "rotated-secret-key") {
		t.Fatalf("storage credentials leaked in view: %s", encodedView)
	}
	storedConfig, err := domain.ParseTicketStorageConfig(settings.value(TicketSettingKeyStorageConfig))
	if err != nil {
		t.Fatalf("parse stored config: %v", err)
	}
	if storedConfig.AccessKeyID != "rotated-access-key" ||
		storedConfig.SecretAccessKey != "rotated-secret-key" {
		t.Fatalf("stored credentials not updated: %+v", storedConfig)
	}

	journal := &domain.TicketStoredObject{
		ObjectKey: "tickets/2026/12/16/journal",
		Endpoint:  ticketTestR2Endpoint,
		Bucket:    ticketTestR2Bucket,
		CreatedAt: time.Now().UTC(),
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}
	if err := repo.CreateStoredObject(ctx, journal); err != nil {
		t.Fatalf("create journal: %v", err)
	}
	if _, err := storageService.UpdateSettings(ctx, TicketSettingsUpdate{
		Storage: &TicketStorageConfigUpdate{
			Endpoint: ticketStringPointer("https://fedcba9876543210fedcba9876543210.r2.cloudflarestorage.com"),
		},
	}); !errors.Is(err, domain.ErrTicketStorageLocked) {
		t.Fatalf("endpoint change with journal error = %v", err)
	}
	if _, err := storageService.UpdateSettings(ctx, TicketSettingsUpdate{
		Storage: &TicketStorageConfigUpdate{Bucket: ticketStringPointer("other-bucket")},
	}); !errors.Is(err, domain.ErrTicketStorageLocked) {
		t.Fatalf("bucket change with journal error = %v", err)
	}

	rotated, err := storageService.UpdateSettings(ctx, TicketSettingsUpdate{
		Storage: &TicketStorageConfigUpdate{
			AccessKeyID:     ticketStringPointer("new-access-key"),
			SecretAccessKey: ticketStringPointer("new-secret-key"),
		},
	})
	if err != nil {
		t.Fatalf("credential rotation failed: %v", err)
	}
	if !rotated.CredentialsConfigured {
		t.Fatalf("credentials not reported configured after rotation")
	}
	resaved, err := storageService.UpdateSettings(ctx, TicketSettingsUpdate{
		Storage: &TicketStorageConfigUpdate{
			AccessKeyID:     ticketStringPointer(" "),
			SecretAccessKey: ticketStringPointer(" "),
		},
	})
	if err != nil {
		t.Fatalf("blank credential preservation failed: %v", err)
	}
	if !resaved.CredentialsConfigured {
		t.Fatalf("blank credentials cleared stored credentials")
	}
	storedConfig, _ = domain.ParseTicketStorageConfig(settings.value(TicketSettingKeyStorageConfig))
	if storedConfig.AccessKeyID != "new-access-key" ||
		storedConfig.SecretAccessKey != "new-secret-key" {
		t.Fatalf("rotated credentials were overwritten: %+v", storedConfig)
	}

	if _, err := storageService.UpdateSettings(ctx, TicketSettingsUpdate{
		NotifyEmails: ticketStringPointer("alpha@example.com;"),
	}); !errors.Is(err, domain.ErrTicketNotifyEmailsInvalid) {
		t.Fatalf("invalid notify list error = %v", err)
	}
	invalidRetention := 0
	if _, err := storageService.UpdateSettings(ctx, TicketSettingsUpdate{
		Storage: &TicketStorageConfigUpdate{RetentionDays: &invalidRetention},
	}); !errors.Is(err, domain.ErrTicketStorageInvalid) {
		t.Fatalf("invalid retention error = %v", err)
	}
	falseValue := false
	if _, err := storageService.UpdateSettings(ctx, TicketSettingsUpdate{
		TicketEnabled: &falseValue,
		Storage: &TicketStorageConfigUpdate{
			Endpoint: ticketStringPointer("http://0123456789abcdef0123456789abcdef.r2.cloudflarestorage.com"),
		},
	}); !errors.Is(err, domain.ErrTicketStorageInvalid) {
		t.Fatalf("invalid endpoint error = %v", err)
	}
	if settings.value(TicketSettingKeyEnabled) != "true" {
		t.Fatalf("failed update changed ticket_enabled: %q", settings.value(TicketSettingKeyEnabled))
	}
}

func TestTicketStorageSubmissionsEnabledIsFailClosed(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		value   *string
		enabled bool
	}{
		{nil, false},
		{ticketStringPointer("false"), false},
		{ticketStringPointer("TRUE"), false},
		{ticketStringPointer(" true "), false},
		{ticketStringPointer("true"), true},
	} {
		settings := newTicketTestSettings(map[string]string{})
		if tc.value != nil {
			settings.set(TicketSettingKeyEnabled, *tc.value)
		}
		storageService := NewTicketStorageService(newTicketTestStorageRepo(), settings, nil)
		enabled, err := storageService.TicketSubmissionsEnabled(context.Background())
		if err != nil {
			t.Fatalf("submissions enabled error: %v", err)
		}
		if enabled != tc.enabled {
			t.Fatalf("value %v enabled = %v", tc.value, enabled)
		}
	}
}

func TestTicketStoragePersistImagesJournalFirstAndDiscard(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC)
	config := ticketTestReadyConfig()
	config.RetentionDays = 14
	backend := newTicketTestStorageBackend()
	backend.config = config
	repo := newTicketTestStorageRepo()
	settings := newTicketTestSettings(map[string]string{
		TicketSettingKeyStorageConfig: ticketTestConfigJSON(t, config),
	})
	storageService := NewTicketStorageService(repo, settings, backend)
	storageService.now = func() time.Time { return now }

	journalSeenBeforePut := 0
	backend.onPut = func(string) {
		if repo.objectCount() > 0 {
			journalSeenBeforePut++
		}
	}
	images := []domain.TicketImage{
		{Name: "one.png", ContentType: "image/png", Data: []byte("one")},
		{Name: "two.jpg", ContentType: "image/jpeg", Data: []byte("two")},
	}
	attachments, objects, err := storageService.PersistImages(ctx, images)
	if err != nil {
		t.Fatalf("persist images failed: %v", err)
	}
	if len(attachments) != 2 || len(objects) != 2 {
		t.Fatalf("unexpected object counts: %d, %d", len(attachments), len(objects))
	}
	if journalSeenBeforePut != 2 {
		t.Fatalf("journal was not written before PUT: %d", journalSeenBeforePut)
	}
	if repo.objectCount() != 2 {
		t.Fatalf("journal count = %d", repo.objectCount())
	}
	for i := range attachments {
		if attachments[i].ID != 0 || attachments[i].Size != int64(len(images[i].Data)) {
			t.Fatalf("unexpected attachment %d: %+v", i, attachments[i])
		}
		if !attachments[i].ExpiresAt.Equal(now.Add(14 * 24 * time.Hour)) {
			t.Fatalf("expiry = %s", attachments[i].ExpiresAt)
		}
		if !strings.HasPrefix(attachments[i].ObjectKey, "tickets/2026/12/16/") {
			t.Fatalf("object key = %q", attachments[i].ObjectKey)
		}
		if attachments[i].Endpoint != config.Endpoint || attachments[i].Bucket != config.Bucket {
			t.Fatalf("attachment target mismatch: %+v", attachments[i])
		}
	}

	failingBackend := newTicketTestStorageBackend()
	failingBackend.config = config
	failingBackend.putFailAt = 2
	failingRepo := newTicketTestStorageRepo()
	failingService := NewTicketStorageService(failingRepo, settings, failingBackend)
	failingService.now = func() time.Time { return now }
	if _, _, err := failingService.PersistImages(ctx, images); err == nil {
		t.Fatal("expected put failure")
	}
	if failingRepo.objectCount() != 0 {
		t.Fatalf("failed upload journals remain: %d", failingRepo.objectCount())
	}
	events := failingBackend.recordedEvents()
	deleteCount := 0
	for _, event := range events {
		if strings.HasPrefix(event, "delete:") {
			deleteCount++
		}
	}
	if deleteCount != 2 {
		t.Fatalf("expected both uploaded objects to be discarded, events: %v", events)
	}

	journalFailRepo := newTicketTestStorageRepo()
	journalFailRepo.failCreateAt = 2
	journalFailBackend := newTicketTestStorageBackend()
	journalFailBackend.config = config
	journalFailService := NewTicketStorageService(journalFailRepo, settings, journalFailBackend)
	journalFailService.now = func() time.Time { return now }
	if _, _, err := journalFailService.PersistImages(ctx, images); err == nil {
		t.Fatal("expected journal insert failure")
	}
	if journalFailRepo.objectCount() != 0 {
		t.Fatalf("partial journal remains: %d", journalFailRepo.objectCount())
	}
	if events := journalFailBackend.recordedEvents(); len(events) != 0 {
		t.Fatalf("PUT occurred without a journal: %v", events)
	}

	disabledBackend := newTicketTestStorageBackend()
	disabledConfig := config
	disabledConfig.Enabled = false
	disabledBackend.config = disabledConfig
	disabledService := NewTicketStorageService(newTicketTestStorageRepo(), settings, disabledBackend)
	disabledService.now = func() time.Time { return now }
	if _, _, err := disabledService.PersistImages(ctx, images); !errors.Is(err, domain.ErrTicketImagesDisabled) {
		t.Fatalf("disabled image upload error = %v", err)
	}
	if events := disabledBackend.recordedEvents(); len(events) != 0 {
		t.Fatalf("disabled upload sent object storage requests: %v", events)
	}
}

func TestTicketStorageReadAttachmentChecksExpiryAndSize(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	backend := newTicketTestStorageBackend()
	backend.config = ticketTestReadyConfig()
	backend.objects["tickets/key"] = []byte("12345")
	backend.contentTypes["tickets/key"] = "image/png"
	storageService := NewTicketStorageService(
		newTicketTestStorageRepo(),
		newTicketTestSettings(nil),
		backend,
	)
	storageService.now = func() time.Time { return now }

	attachment := &domain.TicketAttachment{
		Name:        "screen.png",
		ContentType: "image/png",
		Size:        5,
		ObjectKey:   "tickets/key",
		Endpoint:    ticketTestR2Endpoint,
		Bucket:      ticketTestR2Bucket,
		ExpiresAt:   now.Add(time.Hour),
	}
	data, err := storageService.ReadAttachment(ctx, attachment)
	if err != nil || string(data) != "12345" {
		t.Fatalf("read attachment failed: %q, %v", data, err)
	}

	wrongSize := *attachment
	wrongSize.Size = 4
	if _, err := storageService.ReadAttachment(ctx, &wrongSize); err == nil {
		t.Fatal("expected size mismatch error")
	}

	expired := *attachment
	expired.ExpiresAt = now
	if _, err := storageService.ReadAttachment(ctx, &expired); !errors.Is(err, domain.ErrTicketImageExpired) {
		t.Fatalf("expected expired error, got %v", err)
	}

	missing := *attachment
	missing.ObjectKey = "tickets/missing"
	if _, err := storageService.ReadAttachment(ctx, &missing); !errors.Is(err, domain.ErrTicketImageExpired) {
		t.Fatalf("expected missing object to be expired, got %v", err)
	}

	storageService.now = func() time.Time { return now.Add(2 * time.Hour) }
	if _, err := storageService.ReadAttachment(ctx, attachment); !errors.Is(err, domain.ErrTicketImageExpired) {
		t.Fatalf("expected expiry after read, got %v", err)
	}
}

func TestTicketStorageCleanupDueAndOrphanObjects(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2026, 12, 16, 11, 0, 0, 0, time.UTC)
	backend := newTicketTestStorageBackend()
	backend.config = ticketTestReadyConfig()
	repo := newTicketTestStorageRepo()
	storageService := NewTicketStorageService(repo, newTicketTestSettings(nil), backend)
	storageService.now = func() time.Time { return now }

	objects := []domain.TicketStoredObject{
		{
			ObjectKey: "expired",
			Endpoint:  ticketTestR2Endpoint,
			Bucket:    ticketTestR2Bucket,
			CreatedAt: now.Add(-2 * time.Hour),
			ExpiresAt: now.Add(-time.Minute),
		},
		{
			ObjectKey: "orphan",
			Endpoint:  ticketTestR2Endpoint,
			Bucket:    ticketTestR2Bucket,
			CreatedAt: now.Add(-2 * time.Hour),
			ExpiresAt: now.Add(72 * time.Hour),
		},
		{
			ObjectKey: "attached",
			Endpoint:  ticketTestR2Endpoint,
			Bucket:    ticketTestR2Bucket,
			CreatedAt: now.Add(-2 * time.Hour),
			ExpiresAt: now.Add(72 * time.Hour),
		},
		{
			ObjectKey: "recent-orphan",
			Endpoint:  ticketTestR2Endpoint,
			Bucket:    ticketTestR2Bucket,
			CreatedAt: now.Add(-10 * time.Minute),
			ExpiresAt: now.Add(72 * time.Hour),
		},
	}
	for i := range objects {
		if err := repo.CreateStoredObject(ctx, &objects[i]); err != nil {
			t.Fatalf("create journal: %v", err)
		}
	}
	repo.attachedObjectKey["attached"] = true

	backend.deleteFailure["expired"] = errors.New("r2 delete failed")
	if err := storageService.CleanupObjects(ctx); err == nil {
		t.Fatal("expected cleanup error")
	}
	remaining := repo.objectKeys()
	if len(remaining) != 3 || remaining[0] != "attached" || remaining[1] != "expired" ||
		remaining[2] != "recent-orphan" {
		t.Fatalf("unexpected journals after partial cleanup: %v", remaining)
	}

	delete(backend.deleteFailure, "expired")
	if err := storageService.CleanupObjects(ctx); err != nil {
		t.Fatalf("cleanup retry failed: %v", err)
	}
	remaining = repo.objectKeys()
	if len(remaining) != 2 || remaining[0] != "attached" || remaining[1] != "recent-orphan" {
		t.Fatalf("unexpected journals after cleanup: %v", remaining)
	}

	emptyRepo := newTicketTestStorageRepo()
	emptyBackend := newTicketTestStorageBackend()
	emptyBackend.loadErr = domain.ErrTicketStorageUnavailable
	emptyService := NewTicketStorageService(emptyRepo, newTicketTestSettings(nil), emptyBackend)
	emptyService.now = func() time.Time { return now }
	if err := emptyService.CleanupObjects(ctx); err != nil {
		t.Fatalf("empty cleanup returned error: %v", err)
	}
	if emptyBackend.loadCalls != 0 {
		t.Fatalf("empty cleanup loaded storage config: %d", emptyBackend.loadCalls)
	}
}

func TestTicketStorageSchedulerRunsAndStops(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	backend := newTicketTestStorageBackend()
	backend.config = ticketTestReadyConfig()
	repo := newTicketTestStorageRepo()
	storageService := NewTicketStorageService(repo, newTicketTestSettings(nil), backend)
	storageService.now = func() time.Time { return now }
	object := &domain.TicketStoredObject{
		ObjectKey: "scheduled",
		Endpoint:  ticketTestR2Endpoint,
		Bucket:    ticketTestR2Bucket,
		CreatedAt: now.Add(-2 * time.Hour),
		ExpiresAt: now.Add(-time.Minute),
	}
	if err := repo.CreateStoredObject(ctx, object); err != nil {
		t.Fatalf("create journal: %v", err)
	}

	scheduler := NewTicketCleanupScheduler(storageService)
	scheduler.interval = 5 * time.Millisecond
	stop := scheduler.Start(ctx)
	deadline := time.Now().Add(time.Second)
	for repo.objectCount() != 0 && time.Now().Before(deadline) {
		time.Sleep(2 * time.Millisecond)
	}
	stop()
	if repo.objectCount() != 0 {
		t.Fatal("scheduled cleanup did not remove expired object")
	}
}

func ticketStringPointer(value string) *string {
	return &value
}
