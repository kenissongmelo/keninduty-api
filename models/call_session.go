package models

import (
	"sync"
	"time"
)

// CallSession representa uma sessão de chamada com retentativas
type CallSession struct {
	ID          string       `json:"id"`
	Phone       string       `json:"phone"`
	Message     string       `json:"message"`
	AudioURL    string       `json:"audio_url"`
	AlertID     string       `json:"alert_id,omitempty"`
	RetryCount  int          `json:"retry_count"`
	MaxRetries  int          `json:"max_retries"`
	Status      string       `json:"status"`
	CallSids    []string     `json:"call_sids"`
	LastAttempt time.Time    `json:"last_attempt"`
	CreatedAt   time.Time    `json:"created_at"`
	CompletedAt *time.Time   `json:"completed_at,omitempty"`
	mu          sync.RWMutex `json:"-"`
}

// NewCallSession cria uma nova sessão de chamada
func NewCallSession(phone, message, audioURL string, maxRetries int) *CallSession {
	return &CallSession{
		ID:          generateSessionID(),
		Phone:       phone,
		Message:     message,
		AudioURL:    audioURL,
		RetryCount:  0,
		MaxRetries:  maxRetries,
		Status:      "pending",
		CallSids:    make([]string, 0),
		CreatedAt:   time.Now(),
		LastAttempt: time.Now(),
	}
}

// AddCallSid adiciona um CallSid à sessão
func (c *CallSession) AddCallSid(callSid string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.CallSids = append(c.CallSids, callSid)
}

// IncrementRetry incrementa o contador de tentativas
func (c *CallSession) IncrementRetry() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.RetryCount++
	c.LastAttempt = time.Now()
}

// CanRetry verifica se ainda pode fazer retentativa
func (c *CallSession) CanRetry() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.RetryCount < c.MaxRetries && c.Status != "completed"
}

// MarkCompleted marca a sessão como concluída
func (c *CallSession) MarkCompleted() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Status = "completed"
	now := time.Now()
	c.CompletedAt = &now
}

// MarkFailed marca a sessão como falhada
func (c *CallSession) MarkFailed() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Status = "failed"
	now := time.Now()
	c.CompletedAt = &now
}

// GetStatus retorna o status atual da sessão
func (c *CallSession) GetStatus() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Status
}

// GetRetryCount retorna o número de tentativas
func (c *CallSession) GetRetryCount() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.RetryCount
}

// SetAlertID define o ID do alerta associado à sessão
func (c *CallSession) SetAlertID(alertID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.AlertID = alertID
}

// GetAlertID retorna o ID do alerta associado à sessão
func (c *CallSession) GetAlertID() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.AlertID
}

// generateSessionID gera um ID único para a sessão
func generateSessionID() string {
	return "session_" + time.Now().Format("20060102150405") + "_" + time.Now().Format("000000000")
}
