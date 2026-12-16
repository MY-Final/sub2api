package domain

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const (
	TicketStatusPending    = "pending"
	TicketStatusProcessing = "processing"
	TicketStatusWaiting    = "waiting"
	TicketStatusResolved   = "resolved"
	TicketStatusClosed     = "closed"

	TicketCategoryAPI        = "api"
	TicketCategoryPayment    = "payment"
	TicketCategoryAccount    = "account"
	TicketCategorySuggestion = "suggestion"
	TicketCategoryOther      = "other"

	TicketSenderUser  = "user"
	TicketSenderAdmin = "admin"
	TicketSenderNote  = "note"

	TicketEventStatusChanged = "status_changed"
	TicketEventAssigned      = "assigned"

	TicketMaxOpenCount        = 10
	TicketMaxTitleRunes       = 160
	TicketMaxContentRunes     = 20000
	TicketMaxRelatedFieldRune = 128
	TicketMaxKeywordRunes     = 160
	TicketMaxIdempotencyRunes = 128
	TicketMaxScreenshots      = 3
	TicketMaxScreenshotBytes  = 5 * 1024 * 1024
	TicketDetailPageSize      = 50
	TicketEventPageSize       = 100
	TicketPreviewRunes        = 120
	TicketNotifyExcerptRunes  = 1000

	TicketStorageDefaultRetentionDays = 30
	TicketStorageMinRetentionDays     = 1
	TicketStorageMaxRetentionDays     = 365
	TicketStorageOrphanGrace          = time.Hour
	TicketCleanupMinArchiveDays       = 30
	TicketCleanupMaxArchiveDays       = 3650
)

var (
	TicketStatuses = []string{
		TicketStatusPending,
		TicketStatusProcessing,
		TicketStatusWaiting,
		TicketStatusResolved,
		TicketStatusClosed,
	}
	TicketCategories = []string{
		TicketCategoryAPI,
		TicketCategoryPayment,
		TicketCategoryAccount,
		TicketCategorySuggestion,
		TicketCategoryOther,
	}
)

var (
	ErrTicketDisabled = infraerrors.Forbidden(
		"TICKET_DISABLED",
		"ticket submissions are disabled",
	)
	ErrTicketImagesDisabled = infraerrors.Forbidden(
		"TICKET_IMAGES_DISABLED",
		"ticket image uploads are disabled",
	)
	ErrTicketInvalid = infraerrors.BadRequest(
		"TICKET_INVALID",
		"invalid ticket request",
	)
	ErrTicketNotFound = infraerrors.NotFound(
		"TICKET_NOT_FOUND",
		"ticket not found",
	)
	ErrTicketLimitReached = infraerrors.BadRequest(
		"TICKET_LIMIT_REACHED",
		"you have too many open tickets",
	)
	ErrTicketConflict = infraerrors.Conflict(
		"TICKET_CONFLICT",
		"ticket changed or idempotency key conflicts; refresh and try again",
	)
	ErrTicketForbidden = infraerrors.Forbidden(
		"TICKET_FORBIDDEN",
		"ticket operation is not permitted",
	)
	ErrTicketAssigneeInvalid = infraerrors.BadRequest(
		"TICKET_ASSIGNEE_INVALID",
		"assignee must be an enabled administrator",
	)
	ErrTicketImageExpired = infraerrors.New(
		http.StatusGone,
		"TICKET_IMAGE_EXPIRED",
		"ticket image has expired",
	)
	ErrTicketStorageInvalid = infraerrors.BadRequest(
		"TICKET_STORAGE_INVALID",
		"invalid ticket storage configuration",
	)
	ErrTicketStorageLocked = infraerrors.BadRequest(
		"TICKET_STORAGE_LOCKED",
		"ticket storage endpoint and bucket cannot change while stored objects await deletion",
	)
	ErrTicketStorageUnavailable = infraerrors.ServiceUnavailable(
		"TICKET_STORAGE_UNAVAILABLE",
		"ticket object storage is unavailable",
	)
	ErrTicketObjectNotFound = infraerrors.NotFound(
		"TICKET_OBJECT_NOT_FOUND",
		"ticket object not found",
	)
	ErrTicketNotifyEmailsInvalid = infraerrors.BadRequest(
		"TICKET_NOTIFY_EMAILS_INVALID",
		"invalid ticket notification email address",
	)
	ErrTicketCleanupDaysInvalid = infraerrors.BadRequest(
		"TICKET_CLEANUP_DAYS_INVALID",
		"archive retention days must be between 30 and 3650",
	)
)

var r2HostPattern = regexp.MustCompile(`^[a-f0-9]{32}(\.(eu|fedramp))?\.r2\.cloudflarestorage\.com$`)
var r2BucketPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]{1,61}[a-z0-9]$`)

type TicketActor struct {
	UserID  int64
	IsAdmin bool
}

type TicketUser struct {
	ID       int64
	Username string
	Email    string
	Role     string
	Status   string
}

type TicketRequester struct {
	ID       int64
	Username string
	Email    string
}

type TicketAssignee struct {
	ID       int64
	Username string
}

type Ticket struct {
	ID                int64
	UserID            int64
	Title             string
	Category          string
	RequestID         string
	OrderNumber       string
	ModelName         string
	OccurredAt        int64
	Status            string
	AssigneeID        int64
	Version           int64
	ClosedAt          int64
	IdempotencyKey    string
	RequestHash       string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	Unread            bool
	UserName          string
	AssigneeName      string
	Preview           string
	PreviewSenderType string
}

type TicketMessage struct {
	ID             int64
	TicketID       int64
	SenderID       int64
	SenderType     string
	Content        string
	IdempotencyKey string
	RequestHash    string
	CreatedAt      time.Time
	Attachments    []TicketAttachment
	SenderName     string
	Created        bool
}

type TicketAttachment struct {
	ID          int64
	TicketID    int64
	MessageID   int64
	Name        string
	ContentType string
	Size        int64
	ObjectKey   string
	Endpoint    string
	Bucket      string
	ExpiresAt   time.Time
	CreatedAt   time.Time
}

type TicketEvent struct {
	ID         int64
	TicketID   int64
	ActorID    int64
	Action     string
	FromStatus string
	ToStatus   string
	AssigneeID int64
	CreatedAt  time.Time
}

type TicketStoredObject struct {
	ID        int64
	ObjectKey string
	Endpoint  string
	Bucket    string
	CreatedAt time.Time
	ExpiresAt time.Time
}

type TicketStats struct {
	Pending    int64 `json:"pending"`
	Processing int64 `json:"processing"`
	Waiting    int64 `json:"waiting"`
	Resolved   int64 `json:"resolved"`
	Closed     int64 `json:"closed"`
	All        int64 `json:"all"`
	Unread     int64 `json:"unread"`
}

type TicketDetail struct {
	Ticket    Ticket
	Requester *TicketRequester
	Messages  []TicketMessage
	Events    []TicketEvent
	HasMore   bool
}

type TicketListFilter struct {
	Status     string
	Category   string
	Keyword    string
	UserID     int64
	UnreadOnly bool
	Page       int
	PageSize   int
}

type TicketStorageConfig struct {
	Enabled         bool   `json:"enabled"`
	Endpoint        string `json:"endpoint"`
	Bucket          string `json:"bucket"`
	Region          string `json:"region"`
	AccessKeyID     string `json:"access_key_id"`
	SecretAccessKey string `json:"secret_access_key"`
	RetentionDays   int    `json:"retention_days"`
}

func DefaultTicketStorageConfig() TicketStorageConfig {
	return TicketStorageConfig{
		Region:        "auto",
		RetentionDays: TicketStorageDefaultRetentionDays,
	}
}

func (c TicketStorageConfig) Normalized() TicketStorageConfig {
	c.Endpoint = strings.TrimRight(strings.TrimSpace(c.Endpoint), "/")
	c.Bucket = strings.TrimSpace(c.Bucket)
	c.Region = strings.TrimSpace(c.Region)
	if c.Region == "" {
		c.Region = "auto"
	}
	c.AccessKeyID = strings.TrimSpace(c.AccessKeyID)
	c.SecretAccessKey = strings.TrimSpace(c.SecretAccessKey)
	return c
}

func (c TicketStorageConfig) Validate() error {
	if c.RetentionDays < TicketStorageMinRetentionDays || c.RetentionDays > TicketStorageMaxRetentionDays {
		return ErrTicketStorageInvalid
	}
	if c.Endpoint != "" {
		if err := ValidateR2Endpoint(c.Endpoint); err != nil {
			return err
		}
	}
	if c.Bucket != "" {
		if err := ValidateR2Bucket(c.Bucket); err != nil {
			return err
		}
	}
	if c.Region != "" && (len(c.Region) > 64 || strings.ContainsAny(c.Region, " \t\r\n/")) {
		return ErrTicketStorageInvalid
	}
	if len(c.AccessKeyID) > 256 || len(c.SecretAccessKey) > 1024 {
		return ErrTicketStorageInvalid
	}
	if strings.ContainsAny(c.AccessKeyID, "\r\n") || strings.ContainsAny(c.SecretAccessKey, "\r\n") {
		return ErrTicketStorageInvalid
	}
	if (c.AccessKeyID == "") != (c.SecretAccessKey == "") {
		return ErrTicketStorageInvalid
	}
	if c.Enabled {
		if c.Endpoint == "" || c.Bucket == "" || c.AccessKeyID == "" || c.SecretAccessKey == "" {
			return ErrTicketStorageInvalid
		}
	}
	return nil
}

func (c TicketStorageConfig) Ready() bool {
	return c.Endpoint != "" &&
		c.Bucket != "" &&
		c.AccessKeyID != "" &&
		c.SecretAccessKey != "" &&
		c.Validate() == nil
}

func (c TicketStorageConfig) UploadReady() bool {
	return c.Enabled && c.Ready()
}

func (c TicketStorageConfig) CredentialsConfigured() bool {
	return c.AccessKeyID != "" && c.SecretAccessKey != ""
}

func ValidateR2Endpoint(endpoint string) error {
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return ErrTicketStorageInvalid
	}
	if parsed.Scheme != "https" ||
		parsed.User != nil ||
		parsed.Host == "" ||
		parsed.Port() != "" ||
		(parsed.Path != "" && parsed.Path != "/") ||
		parsed.RawQuery != "" ||
		parsed.ForceQuery ||
		parsed.Fragment != "" ||
		!r2HostPattern.MatchString(parsed.Host) {
		return ErrTicketStorageInvalid
	}
	return nil
}

func ValidateR2Bucket(bucket string) error {
	if !r2BucketPattern.MatchString(bucket) || strings.Contains(bucket, "..") {
		return ErrTicketStorageInvalid
	}
	return nil
}

func ParseTicketStorageConfig(raw string) (TicketStorageConfig, error) {
	if strings.TrimSpace(raw) == "" {
		return DefaultTicketStorageConfig(), nil
	}
	config := DefaultTicketStorageConfig()
	if err := json.Unmarshal([]byte(raw), &config); err != nil {
		return DefaultTicketStorageConfig(), ErrTicketStorageInvalid
	}
	config = config.Normalized()
	if err := config.Validate(); err != nil {
		return DefaultTicketStorageConfig(), err
	}
	return config, nil
}

func NormalizeTicketNotifyEmails(raw string) (string, error) {
	if raw != strings.TrimSpace(raw) {
		return "", ErrTicketNotifyEmailsInvalid
	}
	if raw == "" {
		return "", nil
	}
	if len(raw) > 1024 {
		return "", ErrTicketNotifyEmailsInvalid
	}
	parts := strings.Split(raw, ";")
	normalized := make([]string, 0, len(parts))
	for _, part := range parts {
		address := strings.TrimSpace(part)
		if address == "" || strings.ContainsAny(address, "\r\n") {
			return "", ErrTicketNotifyEmailsInvalid
		}
		parsed, err := mail.ParseAddress(address)
		if err != nil || parsed.Address != address || parsed.Name != "" {
			return "", ErrTicketNotifyEmailsInvalid
		}
		normalized = append(normalized, address)
	}
	return strings.Join(normalized, ";"), nil
}

func SplitTicketNotifyEmails(raw string) []string {
	normalized, err := NormalizeTicketNotifyEmails(raw)
	if err != nil || normalized == "" {
		return nil
	}
	return strings.Split(normalized, ";")
}

func ContainsTicketStatus(status string) bool {
	for _, value := range TicketStatuses {
		if value == status {
			return true
		}
	}
	return false
}

func ContainsTicketCategory(category string) bool {
	for _, value := range TicketCategories {
		if value == category {
			return true
		}
	}
	return false
}

func IsTerminalTicketStatus(status string) bool {
	return status == TicketStatusResolved || status == TicketStatusClosed
}

func IsOpenTicketStatus(status string) bool {
	return status == TicketStatusPending ||
		status == TicketStatusProcessing ||
		status == TicketStatusWaiting
}

func ValidateTicketText(value string, limit int, required bool) bool {
	if !utf8.ValidString(value) {
		return false
	}
	if utf8.RuneCountInString(value) > limit {
		return false
	}
	return !required || strings.TrimSpace(value) != ""
}

func TicketPreviewExcerpt(content string) string {
	collapsed := strings.Join(strings.Fields(content), " ")
	return ticketTruncateRunes(collapsed, TicketPreviewRunes)
}

func TicketNotifyExcerpt(content string) string {
	return ticketTruncateRunes(strings.TrimSpace(content), TicketNotifyExcerptRunes)
}

func ticketTruncateRunes(content string, limit int) string {
	if limit <= 0 || utf8.RuneCountInString(content) <= limit {
		return content
	}
	if limit <= 3 {
		return string([]rune(content)[:limit])
	}
	runes := []rune(content)
	return string(runes[:limit-3]) + "..."
}

type TicketImage struct {
	Name        string
	ContentType string
	Data        []byte
}

func DecodeTicketImage(name string, encoded string) (TicketImage, error) {
	name = strings.TrimSpace(name)
	if !ValidateTicketText(name, TicketMaxTitleRunes, true) {
		return TicketImage{}, ErrTicketInvalid
	}
	payload := strings.TrimSpace(encoded)
	if payload == "" {
		return TicketImage{}, ErrTicketInvalid
	}
	if strings.HasPrefix(payload, "data:") {
		comma := strings.IndexByte(payload, ',')
		if comma < 0 {
			return TicketImage{}, ErrTicketInvalid
		}
		header := strings.ToLower(payload[:comma])
		if header != "data:image/png;base64" && header != "data:image/jpeg;base64" {
			return TicketImage{}, ErrTicketInvalid
		}
		payload = payload[comma+1:]
	}
	data, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		data, err = base64.RawStdEncoding.DecodeString(payload)
	}
	if err != nil || len(data) == 0 || len(data) > TicketMaxScreenshotBytes {
		return TicketImage{}, ErrTicketInvalid
	}
	contentType := detectTicketImageContentType(data)
	if contentType == "" {
		return TicketImage{}, ErrTicketInvalid
	}
	return TicketImage{
		Name:        name,
		ContentType: contentType,
		Data:        data,
	}, nil
}

func detectTicketImageContentType(data []byte) string {
	pngMagic := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}
	if len(data) >= len(pngMagic) {
		matched := true
		for i := range pngMagic {
			if data[i] != pngMagic[i] {
				matched = false
				break
			}
		}
		if matched {
			return "image/png"
		}
	}
	if len(data) >= 3 && data[0] == 0xff && data[1] == 0xd8 && data[2] == 0xff {
		return "image/jpeg"
	}
	return ""
}

func IsTicketErrors(err error, targets ...error) bool {
	for _, target := range targets {
		if errors.Is(err, target) {
			return true
		}
	}
	return false
}
