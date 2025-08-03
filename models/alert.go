package models

import (
	"time"
)

// Alert representa um alerta no sistema
type Alert struct {
	ID         string     `json:"id"`
	Provider   string     `json:"provider"`    // New Relic, DataDog, Grafana, etc.
	Query      string     `json:"query"`       // NRQL query ou query do provider
	Message    string     `json:"message"`     // Mensagem do alerta
	Severity   string     `json:"severity"`    // critical, warning, info
	Status     string     `json:"status"`      // active, resolved, acknowledged
	Phone      string     `json:"phone"`       // Número para chamada
	WebhookURL string     `json:"webhook_url"` // URL do webhook
	CreatedAt  time.Time  `json:"created_at"`
	ResolvedAt *time.Time `json:"resolved_at,omitempty"`

	// Informações de chamada
	Calls         []CallInfo `json:"calls,omitempty"`
	TotalCalls    int        `json:"total_calls"`
	AnsweredCalls int        `json:"answered_calls"`
	RetryCount    int        `json:"retry_count"`
	MaxRetries    int        `json:"max_retries"`

	// Configurações de escalonamento
	EscalationEnabled bool     `json:"escalation_enabled"`
	EscalationDelay   string   `json:"escalation_delay"` // ex: "5m", "1h"
	EscalationPhones  []string `json:"escalation_phones"`

	// Configurações de retry
	RetryDelay string `json:"retry_delay"` // ex: "30s", "1m"

	// Integração com dev-portal
	TeamID         string `json:"team_id"`
	TeamName       string `json:"team_name"`
	OnCallUserID   string `json:"on_call_user_id,omitempty"`
	OnCallUserName string `json:"on_call_user_name,omitempty"`
	OnCallPhone    string `json:"on_call_phone,omitempty"`
	ScheduleID     string `json:"schedule_id,omitempty"`
	ScheduleName   string `json:"schedule_name,omitempty"`

	// Configuração de provider
	ProviderConfig          map[string]interface{} `json:"provider_config,omitempty"`
	AutoCreateProviderAlert bool                   `json:"auto_create_provider_alert"`
}

// CallInfo representa informações de uma chamada
type CallInfo struct {
	SessionID   string    `json:"session_id"`
	CallSid     string    `json:"call_sid"`
	Status      string    `json:"status"`       // answered, failed, busy, no-answer
	Duration    int       `json:"duration"`     // duração em segundos
	AnsweredBy  string    `json:"answered_by"`  // quem atendeu
	RetryNumber int       `json:"retry_number"` // número da tentativa
	CreatedAt   time.Time `json:"created_at"`
}

// NewAlert cria um novo alerta
func NewAlert(provider, query, message, severity, phone, webhookURL string) *Alert {
	return &Alert{
		ID:                generateAlertID(),
		Provider:          provider,
		Query:             query,
		Message:           message,
		Severity:          severity,
		Status:            "active",
		Phone:             phone,
		WebhookURL:        webhookURL,
		CreatedAt:         time.Now(),
		Calls:             make([]CallInfo, 0),
		TotalCalls:        0,
		AnsweredCalls:     0,
		RetryCount:        0,
		MaxRetries:        3,
		EscalationEnabled: false,
		EscalationDelay:   "5m",
		EscalationPhones:  make([]string, 0),
		RetryDelay:        "30s",
	}
}

// AddCall adiciona uma chamada ao alerta
func (a *Alert) AddCall(call CallInfo) {
	a.Calls = append(a.Calls, call)
	a.TotalCalls++

	if call.Status == "answered" {
		a.AnsweredCalls++
	}
}

// MarkResolved marca o alerta como resolvido
func (a *Alert) MarkResolved() {
	a.Status = "resolved"
	now := time.Now()
	a.ResolvedAt = &now
}

// MarkAcknowledged marca o alerta como reconhecido
func (a *Alert) MarkAcknowledged() {
	a.Status = "acknowledged"
}

// IncrementRetry incrementa o contador de retentativas
func (a *Alert) IncrementRetry() {
	a.RetryCount++
}

// CanRetry verifica se ainda pode fazer retentativa
func (a *Alert) CanRetry() bool {
	return a.RetryCount < a.MaxRetries && a.Status == "active"
}

// generateAlertID gera um ID único para o alerta
func generateAlertID() string {
	return "alert_" + time.Now().Format("20060102150405") + "_" + time.Now().Format("000000000")
}
