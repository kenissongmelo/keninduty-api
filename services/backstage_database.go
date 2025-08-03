package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"keninDuty/config"
	"keninDuty/models"
)

// BackstageDatabase implementação do banco de dados usando Backstage
type BackstageDatabase struct {
	config *config.BackstageConfig
	client *http.Client
}

// NewBackstageDatabase cria uma nova instância do banco de dados Backstage
func NewBackstageDatabase() *BackstageDatabase {
	return &BackstageDatabase{
		config: config.GetBackstageConfig(),
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// CreateSession cria uma nova sessão no Backstage
func (db *BackstageDatabase) CreateSession(session *models.CallSession) error {
	if !db.config.Enabled {
		return fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/sessions", db.config.BaseURL)

	payload, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("error marshaling session: %v", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(payload))
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Creating session in Backstage: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return fmt.Errorf("error creating session: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("failed to create session, status: %d", resp.StatusCode)
	}

	log.Printf("✅ Session created successfully in Backstage")
	return nil
}

// GetSession retorna uma sessão do Backstage
func (db *BackstageDatabase) GetSession(sessionID string) (*models.CallSession, error) {
	if !db.config.Enabled {
		return nil, fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/sessions/%s", db.config.BaseURL, sessionID)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Getting session from Backstage: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error getting session: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("sessão não encontrada: %s", sessionID)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("failed to get session, status: %d", resp.StatusCode)
	}

	var session models.CallSession
	if err := json.NewDecoder(resp.Body).Decode(&session); err != nil {
		return nil, fmt.Errorf("error decoding session: %v", err)
	}

	return &session, nil
}

// UpdateSession atualiza uma sessão no Backstage
func (db *BackstageDatabase) UpdateSession(session *models.CallSession) error {
	if !db.config.Enabled {
		return fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/sessions/%s", db.config.BaseURL, session.ID)

	payload, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("error marshaling session: %v", err)
	}

	req, err := http.NewRequest("PUT", url, bytes.NewBuffer(payload))
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Updating session in Backstage: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return fmt.Errorf("error updating session: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("failed to update session, status: %d", resp.StatusCode)
	}

	log.Printf("✅ Session updated successfully in Backstage")
	return nil
}

// GetAllSessions retorna todas as sessões do Backstage
func (db *BackstageDatabase) GetAllSessions() ([]*models.CallSession, error) {
	if !db.config.Enabled {
		return nil, fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/sessions", db.config.BaseURL)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Getting all sessions from Backstage: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error getting sessions: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("failed to get sessions, status: %d", resp.StatusCode)
	}

	var sessions []*models.CallSession
	if err := json.NewDecoder(resp.Body).Decode(&sessions); err != nil {
		return nil, fmt.Errorf("error decoding sessions: %v", err)
	}

	return sessions, nil
}

// DeleteSession deleta uma sessão do Backstage
func (db *BackstageDatabase) DeleteSession(sessionID string) error {
	if !db.config.Enabled {
		return fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/sessions/%s", db.config.BaseURL, sessionID)

	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Deleting session from Backstage: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return fmt.Errorf("error deleting session: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("failed to delete session, status: %d", resp.StatusCode)
	}

	log.Printf("✅ Session deleted successfully from Backstage")
	return nil
}

// GetSessionStats retorna estatísticas das sessões do Backstage
func (db *BackstageDatabase) GetSessionStats() (map[string]interface{}, error) {
	if !db.config.Enabled {
		return nil, fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/sessions/stats", db.config.BaseURL)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Getting session stats from Backstage: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error getting stats: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("failed to get stats, status: %d", resp.StatusCode)
	}

	// Verificar se a resposta é HTML (indicando que o plugin não está configurado)
	contentType := resp.Header.Get("Content-Type")
	if contentType != "" && !strings.Contains(contentType, "application/json") {
		return nil, fmt.Errorf("backstage plugin not configured - received HTML instead of JSON")
	}

	var stats map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		return nil, fmt.Errorf("error decoding stats: %v", err)
	}

	// Adicionar tipo de banco de dados
	stats["database_type"] = "backstage"

	return stats, nil
}

// Ping verifica se o Backstage está funcionando
func (db *BackstageDatabase) Ping() error {
	if !db.config.Enabled {
		return fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/health", db.config.BaseURL)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	resp, err := db.client.Do(req)
	if err != nil {
		return fmt.Errorf("error pinging backstage: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("backstage health check failed, status: %d", resp.StatusCode)
	}

	return nil
}

// GetRetryConfig retorna a configuração de retentativas do Backstage
func (db *BackstageDatabase) GetRetryConfig() (*RetryConfig, error) {
	if !db.config.Enabled {
		return nil, fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/config/retry", db.config.BaseURL)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Getting retry config from Backstage: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error getting retry config: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("failed to get retry config, status: %d", resp.StatusCode)
	}

	var retryConfig RetryConfig
	if err := json.NewDecoder(resp.Body).Decode(&retryConfig); err != nil {
		return nil, fmt.Errorf("error decoding retry config: %v", err)
	}

	return &retryConfig, nil
}

// UpdateRetryConfig atualiza a configuração de retentativas no Backstage
func (db *BackstageDatabase) UpdateRetryConfig(config *RetryConfig) error {
	if !db.config.Enabled {
		return fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/config/retry", db.config.BaseURL)

	payload, err := json.Marshal(config)
	if err != nil {
		return fmt.Errorf("error marshaling retry config: %v", err)
	}

	req, err := http.NewRequest("PUT", url, bytes.NewBuffer(payload))
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Updating retry config in Backstage: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return fmt.Errorf("error updating retry config: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("failed to update retry config, status: %d", resp.StatusCode)
	}

	log.Printf("✅ Retry config updated successfully in Backstage")
	return nil
}

// CreateAlert cria um novo alerta no Backstage
func (db *BackstageDatabase) CreateAlert(alert *models.Alert) error {
	if !db.config.Enabled {
		return fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/alerts", db.config.BaseURL)

	payload, err := json.Marshal(alert)
	if err != nil {
		return fmt.Errorf("error marshaling alert: %v", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(payload))
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Creating alert in Backstage: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return fmt.Errorf("error creating alert: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("failed to create alert, status: %d", resp.StatusCode)
	}

	log.Printf("✅ Alert created successfully in Backstage")
	return nil
}

// GetAlert retorna um alerta do Backstage
func (db *BackstageDatabase) GetAlert(alertID string) (*models.Alert, error) {
	if !db.config.Enabled {
		return nil, fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/alerts/%s", db.config.BaseURL, alertID)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Getting alert from Backstage: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error getting alert: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("alerta não encontrado: %s", alertID)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("failed to get alert, status: %d", resp.StatusCode)
	}

	var alert models.Alert
	if err := json.NewDecoder(resp.Body).Decode(&alert); err != nil {
		return nil, fmt.Errorf("error decoding alert: %v", err)
	}

	return &alert, nil
}

// UpdateAlert atualiza um alerta no Backstage
func (db *BackstageDatabase) UpdateAlert(alert *models.Alert) error {
	if !db.config.Enabled {
		return fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/alerts/%s", db.config.BaseURL, alert.ID)

	payload, err := json.Marshal(alert)
	if err != nil {
		return fmt.Errorf("error marshaling alert: %v", err)
	}

	req, err := http.NewRequest("PUT", url, bytes.NewBuffer(payload))
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Updating alert in Backstage: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return fmt.Errorf("error updating alert: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("failed to update alert, status: %d", resp.StatusCode)
	}

	log.Printf("✅ Alert updated successfully in Backstage")
	return nil
}

// GetAllAlerts retorna todos os alertas do Backstage
func (db *BackstageDatabase) GetAllAlerts() ([]*models.Alert, error) {
	if !db.config.Enabled {
		return nil, fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/alerts", db.config.BaseURL)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Getting all alerts from Backstage: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error getting alerts: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("failed to get alerts, status: %d", resp.StatusCode)
	}

	var alerts []*models.Alert
	if err := json.NewDecoder(resp.Body).Decode(&alerts); err != nil {
		return nil, fmt.Errorf("error decoding alerts: %v", err)
	}

	return alerts, nil
}

// DeleteAlert deleta um alerta do Backstage
func (db *BackstageDatabase) DeleteAlert(alertID string) error {
	if !db.config.Enabled {
		return fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/alerts/%s", db.config.BaseURL, alertID)

	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Deleting alert from Backstage: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return fmt.Errorf("error deleting alert: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("failed to delete alert, status: %d", resp.StatusCode)
	}

	log.Printf("✅ Alert deleted successfully from Backstage")
	return nil
}

// GetAlertsByStatus retorna alertas por status do Backstage
func (db *BackstageDatabase) GetAlertsByStatus(status string) ([]*models.Alert, error) {
	if !db.config.Enabled {
		return nil, fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/alerts?status=%s", db.config.BaseURL, status)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Getting alerts by status from Backstage: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error getting alerts by status: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("failed to get alerts by status, status: %d", resp.StatusCode)
	}

	var alerts []*models.Alert
	if err := json.NewDecoder(resp.Body).Decode(&alerts); err != nil {
		return nil, fmt.Errorf("error decoding alerts: %v", err)
	}

	return alerts, nil
}

// GetAlertStats retorna estatísticas dos alertas do Backstage
func (db *BackstageDatabase) GetAlertStats() (map[string]interface{}, error) {
	if !db.config.Enabled {
		return nil, fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/alerts/stats", db.config.BaseURL)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Getting alert stats from Backstage: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error getting alert stats: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("failed to get alert stats, status: %d", resp.StatusCode)
	}

	var stats map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		return nil, fmt.Errorf("error decoding alert stats: %v", err)
	}

	// Adicionar tipo de banco de dados
	stats["database_type"] = "backstage"

	return stats, nil
}

// Close fecha o banco de dados Backstage
func (db *BackstageDatabase) Close() error {
	// Não há nada para fechar no Backstage
	return nil
}

// Times
func (db *BackstageDatabase) CreateTeam(team *models.Team) error {
	if !db.config.Enabled {
		return fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/teams", db.config.BaseURL)

	payload, err := json.Marshal(team)
	if err != nil {
		return fmt.Errorf("error marshaling team: %v", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(payload))
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Creating team in Backstage: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return fmt.Errorf("error creating team: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("failed to create team, status: %d", resp.StatusCode)
	}

	log.Printf("✅ Team created successfully in Backstage")
	return nil
}

func (db *BackstageDatabase) GetTeam(teamID string) (*models.Team, error) {
	if !db.config.Enabled {
		return nil, fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/teams/%s", db.config.BaseURL, teamID)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Getting team from Backstage: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error getting team: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("time não encontrado: %s", teamID)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("failed to get team, status: %d", resp.StatusCode)
	}

	var team models.Team
	if err := json.NewDecoder(resp.Body).Decode(&team); err != nil {
		return nil, fmt.Errorf("error decoding team: %v", err)
	}

	return &team, nil
}

func (db *BackstageDatabase) UpdateTeam(team *models.Team) error {
	if !db.config.Enabled {
		return fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/teams/%s", db.config.BaseURL, team.ID)

	payload, err := json.Marshal(team)
	if err != nil {
		return fmt.Errorf("error marshaling team: %v", err)
	}

	req, err := http.NewRequest("PUT", url, bytes.NewBuffer(payload))
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Updating team in Backstage: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return fmt.Errorf("error updating team: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("failed to update team, status: %d", resp.StatusCode)
	}

	log.Printf("✅ Team updated successfully in Backstage")
	return nil
}

func (db *BackstageDatabase) GetAllTeams() ([]*models.Team, error) {
	if !db.config.Enabled {
		return nil, fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/teams", db.config.BaseURL)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Getting all teams from Backstage: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error getting teams: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("failed to get teams, status: %d", resp.StatusCode)
	}

	var teams []*models.Team
	if err := json.NewDecoder(resp.Body).Decode(&teams); err != nil {
		return nil, fmt.Errorf("error decoding teams: %v", err)
	}

	return teams, nil
}

func (db *BackstageDatabase) DeleteTeam(teamID string) error {
	if !db.config.Enabled {
		return fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/teams/%s", db.config.BaseURL, teamID)

	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Deleting team from Backstage: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return fmt.Errorf("error deleting team: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("failed to delete team, status: %d", resp.StatusCode)
	}

	log.Printf("✅ Team deleted successfully from Backstage")
	return nil
}

// Schedules (Plantões)
func (db *BackstageDatabase) CreateSchedule(schedule *models.Schedule) error {
	if !db.config.Enabled {
		return fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/schedules", db.config.BaseURL)

	payload, err := json.Marshal(schedule)
	if err != nil {
		return fmt.Errorf("error marshaling schedule: %v", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(payload))
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Creating schedule in Backstage: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return fmt.Errorf("error creating schedule: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("failed to create schedule, status: %d", resp.StatusCode)
	}

	log.Printf("✅ Schedule created successfully in Backstage")
	return nil
}

func (db *BackstageDatabase) GetSchedule(scheduleID string) (*models.Schedule, error) {
	if !db.config.Enabled {
		return nil, fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/schedules/%s", db.config.BaseURL, scheduleID)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Getting schedule from Backstage: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error getting schedule: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("schedule não encontrado: %s", scheduleID)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("failed to get schedule, status: %d", resp.StatusCode)
	}

	var schedule models.Schedule
	if err := json.NewDecoder(resp.Body).Decode(&schedule); err != nil {
		return nil, fmt.Errorf("error decoding schedule: %v", err)
	}

	return &schedule, nil
}

func (db *BackstageDatabase) UpdateSchedule(schedule *models.Schedule) error {
	if !db.config.Enabled {
		return fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/schedules/%s", db.config.BaseURL, schedule.ID)

	payload, err := json.Marshal(schedule)
	if err != nil {
		return fmt.Errorf("error marshaling schedule: %v", err)
	}

	req, err := http.NewRequest("PUT", url, bytes.NewBuffer(payload))
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Updating schedule in Backstage: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return fmt.Errorf("error updating schedule: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("failed to update schedule, status: %d", resp.StatusCode)
	}

	log.Printf("✅ Schedule updated successfully in Backstage")
	return nil
}

func (db *BackstageDatabase) GetAllSchedules() ([]*models.Schedule, error) {
	if !db.config.Enabled {
		return nil, fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/schedules", db.config.BaseURL)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Getting all schedules from Backstage: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error getting schedules: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("failed to get schedules, status: %d", resp.StatusCode)
	}

	var schedules []*models.Schedule
	if err := json.NewDecoder(resp.Body).Decode(&schedules); err != nil {
		return nil, fmt.Errorf("error decoding schedules: %v", err)
	}

	return schedules, nil
}

func (db *BackstageDatabase) DeleteSchedule(scheduleID string) error {
	if !db.config.Enabled {
		return fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/schedules/%s", db.config.BaseURL, scheduleID)

	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Deleting schedule from Backstage: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return fmt.Errorf("error deleting schedule: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("failed to delete schedule, status: %d", resp.StatusCode)
	}

	log.Printf("✅ Schedule deleted successfully from Backstage")
	return nil
}

func (db *BackstageDatabase) GetSchedulesByTeam(teamID string) ([]*models.Schedule, error) {
	if !db.config.Enabled {
		return nil, fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/schedules?teamId=%s", db.config.BaseURL, teamID)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Getting schedules by team from Backstage: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error getting schedules by team: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("failed to get schedules by team, status: %d", resp.StatusCode)
	}

	var schedules []*models.Schedule
	if err := json.NewDecoder(resp.Body).Decode(&schedules); err != nil {
		return nil, fmt.Errorf("error decoding schedules: %v", err)
	}

	return schedules, nil
}

// On-Call
func (db *BackstageDatabase) GetCurrentOnCall(teamID string, alertID string) ([]*models.OnCallInfo, error) {
	if !db.config.Enabled {
		return nil, fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/oncall/current", db.config.BaseURL)
	params := []string{}

	if teamID != "" {
		params = append(params, fmt.Sprintf("teamId=%s", teamID))
	}

	if alertID != "" {
		params = append(params, fmt.Sprintf("alertId=%s", alertID))
	}

	if len(params) > 0 {
		url += "?" + strings.Join(params, "&")
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("🌐 CHAMANDO URL: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error getting current on-call: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("failed to get current on-call, status: %d", resp.StatusCode)
	}

	// Verificar se a resposta é HTML (indicando que o plugin não está configurado)
	contentType := resp.Header.Get("Content-Type")
	if contentType != "" && !strings.Contains(contentType, "application/json") {
		return nil, fmt.Errorf("backstage plugin not configured - received HTML instead of JSON")
	}

	// Estrutura para decodificar a resposta do Backstage
	type BackstageResponse struct {
		Success bool `json:"success"`
		Data    struct {
			Team   interface{}          `json:"team"`
			Alert  interface{}          `json:"alert"`
			Oncall []*models.OnCallInfo `json:"oncall"`
		} `json:"data"`
	}

	var response BackstageResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("error decoding on-call list: %v", err)
	}

	if !response.Success {
		return nil, fmt.Errorf("backstage returned success=false")
	}

	log.Printf("✅ Backstage retornou %d plantonistas", len(response.Data.Oncall))
	return response.Data.Oncall, nil
}

func (db *BackstageDatabase) GetOnCallForAlert(alertID string) (*models.OnCallInfo, error) {
	if !db.config.Enabled {
		return nil, fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/alerts/%s/oncall", db.config.BaseURL, alertID)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Getting on-call for alert from Backstage: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error getting on-call for alert: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("on-call não encontrado para o alerta: %s", alertID)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("failed to get on-call for alert, status: %d", resp.StatusCode)
	}

	var onCallInfo models.OnCallInfo
	if err := json.NewDecoder(resp.Body).Decode(&onCallInfo); err != nil {
		return nil, fmt.Errorf("error decoding on-call info: %v", err)
	}

	return &onCallInfo, nil
}

func (db *BackstageDatabase) AssignOnCallToAlert(alertID string, onCallInfo *models.OnCallInfo) error {
	if !db.config.Enabled {
		return fmt.Errorf("backstage integration is disabled")
	}

	url := fmt.Sprintf("%s/api/keninduty/alerts/%s/assign-oncall", db.config.BaseURL, alertID)

	payload, err := json.Marshal(onCallInfo)
	if err != nil {
		return fmt.Errorf("error marshaling on-call info: %v", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(payload))
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	log.Printf("📞 Assigning on-call to alert in Backstage: %s", url)

	resp, err := db.client.Do(req)
	if err != nil {
		return fmt.Errorf("error assigning on-call to alert: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("failed to assign on-call to alert, status: %d", resp.StatusCode)
	}

	log.Printf("✅ On-call assigned successfully to alert in Backstage")
	return nil
}
