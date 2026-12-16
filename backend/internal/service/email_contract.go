package service

import "context"

const (
	EmailTemplateKeyVerify   = "verify"
	EmailTemplateKeyReset    = "reset"
	EmailTemplateKeyBinding  = "binding"
	EmailTemplateKeyQuota    = "quota"
	EmailTemplateKeySecurity = "security"
	EmailTemplateKeyTicket   = "ticket"
	EmailTemplateKeyUsage    = "usage"
)

const (
	EmailPurposeVerify       = "verify"
	EmailPurposeReset        = "reset"
	EmailPurposeBinding      = "binding"
	EmailPurposeSecurity     = "security"
	EmailPurposeQuota        = "quota"
	EmailPurposeUsage        = "usage"
	EmailPurposeTicket       = "ticket"
	EmailPurposeNotification = "notification"
)

type EmailPurposeSendInput struct {
	Purpose     string
	Recipient   string
	Locale      string
	Variables   map[string]string
	TrustedHTML map[string]string
}

type EmailPurposeSender interface {
	SendByPurpose(ctx context.Context, input EmailPurposeSendInput) error
}
