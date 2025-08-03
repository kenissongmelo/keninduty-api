package services

import (
	"keninDuty/models"
	"time"
)

// Database interface para diferentes tipos de armazenamento
type Database interface {
	// Sessões
	CreateSession(session *models.CallSession) error
	GetSession(sessionID string) (*models.CallSession, error)
	UpdateSession(session *models.CallSession) error
	GetAllSessions() ([]*models.CallSession, error)
	DeleteSession(sessionID string) error

	// Alertas
	CreateAlert(alert *models.Alert) error
	GetAlert(alertID string) (*models.Alert, error)
	UpdateAlert(alert *models.Alert) error
	GetAllAlerts() ([]*models.Alert, error)
	DeleteAlert(alertID string) error
	GetAlertsByStatus(status string) ([]*models.Alert, error)

	// Estatísticas
	GetSessionStats() (map[string]interface{}, error)
	GetAlertStats() (map[string]interface{}, error)

	// Configurações
	GetRetryConfig() (*RetryConfig, error)
	UpdateRetryConfig(config *RetryConfig) error

	// Times
	CreateTeam(team *models.Team) error
	GetTeam(teamID string) (*models.Team, error)
	UpdateTeam(team *models.Team) error
	GetAllTeams() ([]*models.Team, error)
	DeleteTeam(teamID string) error

	// Schedules (Plantões)
	CreateSchedule(schedule *models.Schedule) error
	GetSchedule(scheduleID string) (*models.Schedule, error)
	UpdateSchedule(schedule *models.Schedule) error
	GetAllSchedules() ([]*models.Schedule, error)
	DeleteSchedule(scheduleID string) error
	GetSchedulesByTeam(teamID string) ([]*models.Schedule, error)

	// On-Call
	GetCurrentOnCall(teamID string, alertID string) ([]*models.OnCallInfo, error)
	GetOnCallForAlert(alertID string) (*models.OnCallInfo, error)
	AssignOnCallToAlert(alertID string, onCallInfo *models.OnCallInfo) error

	// Health check
	Ping() error
	Close() error
}

// RetryConfig configuração de retentativas
type RetryConfig struct {
	MaxRetries  int           `json:"max_retries"`
	RetryDelay  time.Duration `json:"retry_delay"`
	ShouldRetry []string      `json:"should_retry"` // status que devem fazer retry
}

// DatabaseType tipo de banco de dados
type DatabaseType string

const (
	DatabaseTypeMemory    DatabaseType = "memory"
	DatabaseTypeBackstage DatabaseType = "backstage"
)
