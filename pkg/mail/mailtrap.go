package mail

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"example.com/shopping-cart/internal/utils"
	"example.com/shopping-cart/pkg/logger"
	"github.com/rs/zerolog"
)

type MailtrapConfig struct {
	MailSender     string
	NameSender     string
	MailTrapUrl    string
	MailtrapApiKey string
}

type MailtrapProvider struct {
	client *http.Client
	config *MailtrapConfig
	logger *zerolog.Logger
}

func NewMailtrapProvider(config *MailConfig) (EmailProviderService, error) {
	mailtrapCfg, ok := config.ProviderConfig["mailtrap"].(map[string]any)
	if !ok {
		return nil, utils.NewError("Invalid or missing mailtrap config", utils.ErrCodeInternal)
	}
	return &MailtrapProvider{
		client: &http.Client{Timeout: config.Timeout},
		config: &MailtrapConfig{
			MailSender:     mailtrapCfg["mail_sender"].(string),
			NameSender:     mailtrapCfg["name_sender"].(string),
			MailTrapUrl:    mailtrapCfg["mailtrap_url"].(string),
			MailtrapApiKey: mailtrapCfg["mailtrap_api_key"].(string),
		},
		logger: config.Logger,
	}, nil
}

func (m *MailtrapProvider) SendMail(ctx context.Context, email *Email) error {
	traceID := logger.GetTraceID(ctx)
	start := time.Now()

	email.From = Address{
		Email: m.config.MailSender,
		Name:  m.config.NameSender,
	}

	payload, err := json.Marshal(email)
	if err != nil {
		return utils.WrapError("Failed to marshall email", utils.ErrCodeInternal, err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.config.MailTrapUrl, bytes.NewReader(payload))
	if err != nil {
		return utils.WrapError("Failed to create request", utils.ErrCodeInternal, err)
	}

	req.Header.Add("Authorization", "Bearer "+m.config.MailtrapApiKey)
	req.Header.Add("Content-type", "application/json")

	resp, err := m.client.Do(req)
	if err != nil {
		m.logger.
			Error().
			Str("trace_id", traceID).
			Dur("duration", time.Since(start)).
			Str("operation", "send_mail").
			Err(err).
			Msg("Failed to send request")
		return utils.WrapError("Failed to send request", utils.ErrCodeInternal, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		m.logger.Error().
			Str("trace_id", traceID).
			Dur("duration", time.Since(start)).
			Str("operation", "send_mail").
			Int("status_code", resp.StatusCode).
			Msg("Unexpected response from mailtrap")

		return utils.NewError(fmt.Sprintf("Unexpected response from mailtrap with code %d: %s", resp.StatusCode, string(body)), utils.ErrCodeInternal)
	}

	return nil
}
