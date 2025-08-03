package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

// BackstageConfig configuração para integração com Backstage
type BackstageConfig struct {
	BaseURL    string
	WebhookURL string
	Enabled    bool
}

// CallStatusWebhook payload para enviar status para o Backstage
type CallStatusWebhook struct {
	SessionID  string `json:"sessionId"`
	AlertID    string `json:"alertId"`
	Status     string `json:"status"`
	Phone      string `json:"phone"`
	Message    string `json:"message"`
	CallSid    string `json:"callSid,omitempty"`
	Duration   int    `json:"duration,omitempty"`
	AnsweredBy string `json:"answeredBy,omitempty"`
	RetryCount int    `json:"retryCount"`
	MaxRetries int    `json:"maxRetries"`
}

// GetBackstageConfig obtém configuração do Backstage
func GetBackstageConfig() *BackstageConfig {
	baseURL := os.Getenv("BACKSTAGE_BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:3000"
	}

	webhookURL := os.Getenv("BACKSTAGE_WEBHOOK_URL")
	if webhookURL == "" {
		webhookURL = fmt.Sprintf("%s/api/keninduty/webhook/call-status", baseURL)
	}

	enabled := os.Getenv("BACKSTAGE_INTEGRATION_ENABLED") == "true"

	return &BackstageConfig{
		BaseURL:    baseURL,
		WebhookURL: webhookURL,
		Enabled:    enabled,
	}
}

// NotifyBackstage envia status da chamada para o Backstage
func NotifyBackstage(webhook CallStatusWebhook) error {
	config := GetBackstageConfig()

	if !config.Enabled {
		log.Printf("📞 Backstage integration disabled, skipping notification")
		return nil
	}

	// Preparar payload
	payload, err := json.Marshal(webhook)
	if err != nil {
		return fmt.Errorf("error marshaling webhook payload: %v", err)
	}

	// Fazer requisição HTTP
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	req, err := http.NewRequest("POST", config.WebhookURL, bytes.NewBuffer(payload))
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Sending webhook to Backstage: %s", config.WebhookURL)
	log.Printf("📞 Payload: %s", string(payload))

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("error sending webhook: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("webhook failed with status: %d", resp.StatusCode)
	}

	log.Printf("✅ Webhook sent successfully to Backstage")
	return nil
}
