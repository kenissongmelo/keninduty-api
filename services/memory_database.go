package services

import (
	"fmt"
	"sync"
	"time"

	"keninDuty/models"
)

// MemoryDatabase implementação em memória do banco de dados
type MemoryDatabase struct {
	sessions    map[string]*models.CallSession
	alerts      map[string]*models.Alert
	teams       map[string]*models.Team
	schedules   map[string]*models.Schedule
	onCallInfo  map[string]*models.OnCallInfo // alertID -> OnCallInfo
	retryConfig *RetryConfig
	mu          sync.RWMutex
}

// NewMemoryDatabase cria uma nova instância do banco de dados em memória
func NewMemoryDatabase() *MemoryDatabase {
	return &MemoryDatabase{
		sessions:   make(map[string]*models.CallSession),
		alerts:     make(map[string]*models.Alert),
		teams:      make(map[string]*models.Team),
		schedules:  make(map[string]*models.Schedule),
		onCallInfo: make(map[string]*models.OnCallInfo),
		retryConfig: &RetryConfig{
			MaxRetries:  3,
			RetryDelay:  30 * time.Second,
			ShouldRetry: []string{"busy", "failed", "no-answer"},
		},
	}
}

// CreateSession cria uma nova sessão
func (db *MemoryDatabase) CreateSession(session *models.CallSession) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	db.sessions[session.ID] = session
	return nil
}

// GetSession retorna uma sessão pelo ID
func (db *MemoryDatabase) GetSession(sessionID string) (*models.CallSession, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	session, exists := db.sessions[sessionID]
	if !exists {
		return nil, fmt.Errorf("sessão não encontrada: %s", sessionID)
	}

	return session, nil
}

// UpdateSession atualiza uma sessão existente
func (db *MemoryDatabase) UpdateSession(session *models.CallSession) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if _, exists := db.sessions[session.ID]; !exists {
		return fmt.Errorf("sessão não encontrada: %s", session.ID)
	}

	db.sessions[session.ID] = session
	return nil
}

// GetAllSessions retorna todas as sessões
func (db *MemoryDatabase) GetAllSessions() ([]*models.CallSession, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	sessions := make([]*models.CallSession, 0, len(db.sessions))
	for _, session := range db.sessions {
		sessions = append(sessions, session)
	}

	return sessions, nil
}

// DeleteSession deleta uma sessão
func (db *MemoryDatabase) DeleteSession(sessionID string) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if _, exists := db.sessions[sessionID]; !exists {
		return fmt.Errorf("sessão não encontrada: %s", sessionID)
	}

	delete(db.sessions, sessionID)
	return nil
}

// GetSessionStats retorna estatísticas das sessões
func (db *MemoryDatabase) GetSessionStats() (map[string]interface{}, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	total := len(db.sessions)
	completed := 0
	failed := 0
	pending := 0

	for _, session := range db.sessions {
		switch session.GetStatus() {
		case "completed":
			completed++
		case "failed":
			failed++
		case "pending":
			pending++
		}
	}

	return map[string]interface{}{
		"total_sessions": total,
		"completed":      completed,
		"failed":         failed,
		"pending":        pending,
		"database_type":  "memory",
	}, nil
}

// Ping verifica se o banco está funcionando
func (db *MemoryDatabase) Ping() error {
	return nil
}

// GetRetryConfig retorna a configuração de retentativas
func (db *MemoryDatabase) GetRetryConfig() (*RetryConfig, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	return db.retryConfig, nil
}

// UpdateRetryConfig atualiza a configuração de retentativas
func (db *MemoryDatabase) UpdateRetryConfig(config *RetryConfig) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	db.retryConfig = config
	return nil
}

// CreateAlert cria um novo alerta
func (db *MemoryDatabase) CreateAlert(alert *models.Alert) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	db.alerts[alert.ID] = alert
	return nil
}

// GetAlert retorna um alerta pelo ID
func (db *MemoryDatabase) GetAlert(alertID string) (*models.Alert, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	alert, exists := db.alerts[alertID]
	if !exists {
		return nil, fmt.Errorf("alerta não encontrado: %s", alertID)
	}

	return alert, nil
}

// UpdateAlert atualiza um alerta existente
func (db *MemoryDatabase) UpdateAlert(alert *models.Alert) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if _, exists := db.alerts[alert.ID]; !exists {
		return fmt.Errorf("alerta não encontrado: %s", alert.ID)
	}

	db.alerts[alert.ID] = alert
	return nil
}

// GetAllAlerts retorna todos os alertas
func (db *MemoryDatabase) GetAllAlerts() ([]*models.Alert, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	alerts := make([]*models.Alert, 0, len(db.alerts))
	for _, alert := range db.alerts {
		alerts = append(alerts, alert)
	}

	return alerts, nil
}

// DeleteAlert deleta um alerta
func (db *MemoryDatabase) DeleteAlert(alertID string) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if _, exists := db.alerts[alertID]; !exists {
		return fmt.Errorf("alerta não encontrado: %s", alertID)
	}

	delete(db.alerts, alertID)
	return nil
}

// GetAlertsByStatus retorna alertas por status
func (db *MemoryDatabase) GetAlertsByStatus(status string) ([]*models.Alert, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	alerts := make([]*models.Alert, 0)
	for _, alert := range db.alerts {
		if alert.Status == status {
			alerts = append(alerts, alert)
		}
	}

	return alerts, nil
}

// GetAlertStats retorna estatísticas dos alertas
func (db *MemoryDatabase) GetAlertStats() (map[string]interface{}, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	total := len(db.alerts)
	active := 0
	resolved := 0
	acknowledged := 0

	for _, alert := range db.alerts {
		switch alert.Status {
		case "active":
			active++
		case "resolved":
			resolved++
		case "acknowledged":
			acknowledged++
		}
	}

	return map[string]interface{}{
		"total_alerts":  total,
		"active":        active,
		"resolved":      resolved,
		"acknowledged":  acknowledged,
		"database_type": "memory",
	}, nil
}

// Close fecha o banco de dados
func (db *MemoryDatabase) Close() error {
	db.mu.Lock()
	defer db.mu.Unlock()

	db.sessions = make(map[string]*models.CallSession)
	db.alerts = make(map[string]*models.Alert)
	return nil
}

// Times
func (db *MemoryDatabase) CreateTeam(team *models.Team) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	db.teams[team.ID] = team
	return nil
}

func (db *MemoryDatabase) GetTeam(teamID string) (*models.Team, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	team, exists := db.teams[teamID]
	if !exists {
		return nil, fmt.Errorf("time não encontrado: %s", teamID)
	}

	return team, nil
}

func (db *MemoryDatabase) UpdateTeam(team *models.Team) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if _, exists := db.teams[team.ID]; !exists {
		return fmt.Errorf("time não encontrado: %s", team.ID)
	}

	db.teams[team.ID] = team
	return nil
}

func (db *MemoryDatabase) GetAllTeams() ([]*models.Team, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	teams := make([]*models.Team, 0, len(db.teams))
	for _, team := range db.teams {
		teams = append(teams, team)
	}

	return teams, nil
}

func (db *MemoryDatabase) DeleteTeam(teamID string) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if _, exists := db.teams[teamID]; !exists {
		return fmt.Errorf("time não encontrado: %s", teamID)
	}

	delete(db.teams, teamID)
	return nil
}

// Schedules (Plantões)
func (db *MemoryDatabase) CreateSchedule(schedule *models.Schedule) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	db.schedules[schedule.ID] = schedule
	return nil
}

func (db *MemoryDatabase) GetSchedule(scheduleID string) (*models.Schedule, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	schedule, exists := db.schedules[scheduleID]
	if !exists {
		return nil, fmt.Errorf("schedule não encontrado: %s", scheduleID)
	}

	return schedule, nil
}

func (db *MemoryDatabase) UpdateSchedule(schedule *models.Schedule) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if _, exists := db.schedules[schedule.ID]; !exists {
		return fmt.Errorf("schedule não encontrado: %s", schedule.ID)
	}

	db.schedules[schedule.ID] = schedule
	return nil
}

func (db *MemoryDatabase) GetAllSchedules() ([]*models.Schedule, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	schedules := make([]*models.Schedule, 0, len(db.schedules))
	for _, schedule := range db.schedules {
		schedules = append(schedules, schedule)
	}

	return schedules, nil
}

func (db *MemoryDatabase) DeleteSchedule(scheduleID string) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if _, exists := db.schedules[scheduleID]; !exists {
		return fmt.Errorf("schedule não encontrado: %s", scheduleID)
	}

	delete(db.schedules, scheduleID)
	return nil
}

func (db *MemoryDatabase) GetSchedulesByTeam(teamID string) ([]*models.Schedule, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	var schedules []*models.Schedule
	for _, schedule := range db.schedules {
		if schedule.TeamID == teamID {
			schedules = append(schedules, schedule)
		}
	}

	return schedules, nil
}

// On-Call
func (db *MemoryDatabase) GetCurrentOnCall(teamID string, alertID string) ([]*models.OnCallInfo, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	// Buscar schedules do time
	var schedules []*models.Schedule
	for _, schedule := range db.schedules {
		if schedule.TeamID == teamID {
			schedules = append(schedules, schedule)
		}
	}

	if len(schedules) == 0 {
		return nil, fmt.Errorf("nenhum schedule encontrado para o time: %s", teamID)
	}

	// Para simplificar, vamos retornar o primeiro shift ativo de cada schedule
	var onCallList []*models.OnCallInfo
	now := time.Now()
	currentHour := now.Hour()
	currentMinute := now.Minute()
	currentTime := currentHour*60 + currentMinute // minutos desde meia-noite
	currentDay := int(now.Weekday())              // 0=Sunday, 1=Monday, etc.

	for _, schedule := range schedules {
		for _, shift := range schedule.Shifts {
			// Verificar se o shift está ativo hoje
			isActiveToday := false
			for _, day := range shift.DaysOfWeek {
				if day == currentDay {
					isActiveToday = true
					break
				}
			}

			if !isActiveToday {
				continue
			}

			// Verificar se o shift está ativo agora
			startMinutes := parseTimeToMinutes(shift.StartTime)
			endMinutes := parseTimeToMinutes(shift.EndTime)

			isActiveNow := false
			if startMinutes <= endMinutes {
				// Shift normal (mesmo dia)
				isActiveNow = currentTime >= startMinutes && currentTime < endMinutes
			} else {
				// Shift que cruza meia-noite
				isActiveNow = currentTime >= startMinutes || currentTime < endMinutes
			}

			if isActiveNow {
				// Buscar informações do time
				team, exists := db.teams[schedule.TeamID]
				if !exists {
					continue
				}

				// Buscar informações do usuário no time
				var userEmail string
				for _, member := range team.Members {
					if member.UserID == shift.UserID {
						userEmail = member.Email
						break
					}
				}

				onCallInfo := &models.OnCallInfo{
					UserID:       shift.UserID,
					UserName:     shift.UserName,
					Phone:        shift.Phone,
					Email:        userEmail,
					TeamID:       schedule.TeamID,
					TeamName:     team.Name,
					ScheduleID:   schedule.ID,
					ScheduleName: schedule.Name,
					StartTime:    now,
					EndTime:      now.Add(24 * time.Hour), // Simplificado
				}

				onCallList = append(onCallList, onCallInfo)
			}
		}
	}

	return onCallList, nil
}

// parseTimeToMinutes converte uma string de tempo (HH:MM) para minutos desde meia-noite
func parseTimeToMinutes(timeStr string) int {
	var hour, minute int
	fmt.Sscanf(timeStr, "%d:%d", &hour, &minute)
	return hour*60 + minute
}

func (db *MemoryDatabase) GetOnCallForAlert(alertID string) (*models.OnCallInfo, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	onCall, exists := db.onCallInfo[alertID]
	if !exists {
		return nil, fmt.Errorf("on-call não encontrado para o alerta: %s", alertID)
	}

	return onCall, nil
}

func (db *MemoryDatabase) AssignOnCallToAlert(alertID string, onCallInfo *models.OnCallInfo) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	db.onCallInfo[alertID] = onCallInfo
	return nil
}
