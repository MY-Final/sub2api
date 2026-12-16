package dto

import "github.com/Wei-Shaw/sub2api/internal/service"

type EmailCenterTemplateListResponse struct {
	Items   []service.EmailTemplateDetail `json:"items"`
	Locales []string                      `json:"locales"`
}

type EmailCenterTemplateUpdateRequest struct {
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

type EmailCenterTemplatePreviewRequest struct {
	Key         string            `json:"key"`
	Locale      string            `json:"locale"`
	Subject     string            `json:"subject"`
	Body        string            `json:"body"`
	Brand       *string           `json:"brand"`
	Footer      *string           `json:"footer"`
	Variables   map[string]string `json:"variables"`
	TrustedHTML map[string]string `json:"trusted_html"`
}

type EmailCenterLayoutUpdateRequest struct {
	Brand  string `json:"brand"`
	Footer string `json:"footer"`
}

type EmailCenterPurposeRoutingRequest struct {
	Global   string            `json:"global"`
	Purposes map[string]string `json:"purposes"`
}

func (r EmailCenterPurposeRoutingRequest) ToService() service.EmailPurposeRouting {
	purposes := make(map[string]string, len(r.Purposes))
	for key, value := range r.Purposes {
		purposes[key] = value
	}
	return service.EmailPurposeRouting{
		Global:   r.Global,
		Purposes: purposes,
	}
}

type EmailCenterResendConfigRequest struct {
	APIKey      string `json:"api_key"`
	From        string `json:"from"`
	ReplyTo     string `json:"reply_to"`
	ClearAPIKey bool   `json:"clear_api_key"`
}

func (r EmailCenterResendConfigRequest) ToService() service.ResendConfigUpdateInput {
	return service.ResendConfigUpdateInput{
		APIKey:      r.APIKey,
		From:        r.From,
		ReplyTo:     r.ReplyTo,
		ClearAPIKey: r.ClearAPIKey,
	}
}

type EmailCenterResendQuotaRequest struct {
	Daily   *int64 `json:"daily"`
	Monthly *int64 `json:"monthly"`
}
