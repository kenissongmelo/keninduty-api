package services

import (
	"fmt"
	"log"

	"keninDuty/models"
)

// OnCallService gerencia o fluxo de on-call e plantão
type OnCallService struct {
	db          Database
	callService *CallServiceImpl
}

// NewOnCallService cria uma nova instância do serviço de on-call
func NewOnCallService(db Database, callService *CallServiceImpl) *OnCallService {
	return &OnCallService{
		db:          db,
		callService: callService,
	}
}

// ProcessAlertWithOnCall processa um alerta verificando quem está de plantão
func (s *OnCallService) ProcessAlertWithOnCall(alert *models.Alert) error {
	log.Printf("🚨 Processando alerta com on-call: %s (Team: %s)", alert.ID, alert.TeamName)

	// Verificar se o alerta tem um time associado
	if alert.TeamID == "" {
		return fmt.Errorf("alerta não tem time associado")
	}

	// Log da URL que será chamada para buscar plantonistas
	if backstageDB, ok := s.db.(*BackstageDatabase); ok {
		url := fmt.Sprintf("%s/api/keninduty/oncall/current?teamId=%s&alertId=%s", backstageDB.config.BaseURL, alert.TeamID, alert.ID)
		log.Printf("🌐 URL da busca de plantonistas para alerta: %s", url)
	}

	// Buscar quem está de plantão para o time, passando o ID do alerta
	onCallList, err := s.db.GetCurrentOnCall(alert.TeamID, alert.ID)
	if err != nil {
		log.Printf("❌ Erro ao buscar on-call para o time %s: %v", alert.TeamID, err)
		return fmt.Errorf("erro ao buscar on-call: %v", err)
	}

	if len(onCallList) == 0 {
		log.Printf("⚠️ Nenhum plantonista encontrado para o time %s", alert.TeamID)
		return fmt.Errorf("nenhum plantonista disponível para o time %s", alert.TeamID)
	}

	// Pegar o primeiro plantonista (pode ser expandido para rotação)
	onCall := onCallList[0]
	log.Printf("📞 Plantonista encontrado: %s (%s) - %s", onCall.UserName, onCall.Phone, onCall.TeamName)

	// Atualizar o alerta com as informações do plantonista
	alert.OnCallUserID = onCall.UserID
	alert.OnCallUserName = onCall.UserName
	alert.OnCallPhone = onCall.Phone
	alert.ScheduleID = onCall.ScheduleID
	alert.ScheduleName = onCall.ScheduleName

	// Salvar o alerta atualizado
	if err := s.db.UpdateAlert(alert); err != nil {
		log.Printf("❌ Erro ao atualizar alerta com on-call: %v", err)
		return fmt.Errorf("erro ao atualizar alerta: %v", err)
	}

	// Associar o on-call ao alerta
	if err := s.db.AssignOnCallToAlert(alert.ID, onCall); err != nil {
		log.Printf("❌ Erro ao associar on-call ao alerta: %v", err)
		return fmt.Errorf("erro ao associar on-call: %v", err)
	}

	// Fazer a chamada para o plantonista
	log.Printf("📞 Iniciando chamada para plantonista: %s (%s)", onCall.UserName, onCall.Phone)

	// Criar mensagem personalizada para o plantonista
	message := fmt.Sprintf("Alerta crítico para o time %s. %s", alert.TeamName, alert.Message)

	// Iniciar a chamada
	result, err := s.callService.MakeCallWithTTS(onCall.Phone, message, alert.ID)
	if err != nil {
		log.Printf("❌ Erro ao fazer chamada para plantonista: %v", err)
		return fmt.Errorf("erro ao fazer chamada: %v", err)
	}

	log.Printf("✅ Chamada iniciada para plantonista. Session ID: %s", result.SessionID)
	return nil
}

// GetCurrentOnCallForTeam retorna quem está de plantão para um time específico
func (s *OnCallService) GetCurrentOnCallForTeam(teamID string) ([]*models.OnCallInfo, error) {
	log.Printf("🔍 Buscando plantonistas para o time: %s", teamID)

	// Log da URL que será chamada (baseado na configuração do Backstage)
	if backstageDB, ok := s.db.(*BackstageDatabase); ok {
		url := fmt.Sprintf("%s/api/keninduty/oncall/current", backstageDB.config.BaseURL)
		if teamID != "" {
			url += fmt.Sprintf("?teamId=%s", teamID)
		}
		log.Printf("🌐 URL da busca de plantonistas: %s", url)
	}

	onCallList, err := s.db.GetCurrentOnCall(teamID, "")
	if err != nil {
		log.Printf("❌ Erro ao buscar on-call: %v", err)
		return nil, fmt.Errorf("erro ao buscar on-call: %v", err)
	}

	log.Printf("✅ Encontrados %d plantonistas para o time %s", len(onCallList), teamID)
	return onCallList, nil
}

// GetCurrentOnCallForTeamWithAlert retorna quem está de plantão para um time específico, incluindo o ID do alerta
func (s *OnCallService) GetCurrentOnCallForTeamWithAlert(teamID string, alertID string) ([]*models.OnCallInfo, error) {
	log.Printf("🔍 Buscando plantonistas para o time: %s (Alerta: %s)", teamID, alertID)

	// Log da URL que será chamada (baseado na configuração do Backstage)
	if backstageDB, ok := s.db.(*BackstageDatabase); ok {
		url := fmt.Sprintf("%s/api/keninduty/oncall/current?teamId=%s&alertId=%s", backstageDB.config.BaseURL, teamID, alertID)
		log.Printf("🌐 URL da busca de plantonistas: %s", url)
	}

	onCallList, err := s.db.GetCurrentOnCall(teamID, alertID)
	if err != nil {
		log.Printf("❌ Erro ao buscar on-call: %v", err)
		return nil, fmt.Errorf("erro ao buscar on-call: %v", err)
	}

	log.Printf("✅ Encontrados %d plantonistas para o time %s", len(onCallList), teamID)
	return onCallList, nil
}

// GetOnCallForAlert retorna informações de on-call para um alerta específico
func (s *OnCallService) GetOnCallForAlert(alertID string) (*models.OnCallInfo, error) {
	log.Printf("🔍 Buscando on-call para o alerta: %s", alertID)

	onCall, err := s.db.GetOnCallForAlert(alertID)
	if err != nil {
		log.Printf("❌ Erro ao buscar on-call para alerta: %v", err)
		return nil, fmt.Errorf("erro ao buscar on-call: %v", err)
	}

	log.Printf("✅ On-call encontrado para o alerta %s: %s", alertID, onCall.UserName)
	return onCall, nil
}

// AssignOnCallToAlert associa um plantonista a um alerta
func (s *OnCallService) AssignOnCallToAlert(alertID string, onCallInfo *models.OnCallInfo) error {
	log.Printf("🔗 Associando plantonista %s ao alerta %s", onCallInfo.UserName, alertID)

	if err := s.db.AssignOnCallToAlert(alertID, onCallInfo); err != nil {
		log.Printf("❌ Erro ao associar on-call ao alerta: %v", err)
		return fmt.Errorf("erro ao associar on-call: %v", err)
	}

	log.Printf("✅ Plantonista associado com sucesso ao alerta")
	return nil
}

// CheckOnCallAvailability verifica se há plantonistas disponíveis para um time
func (s *OnCallService) CheckOnCallAvailability(teamID string) (bool, error) {
	log.Printf("🔍 Verificando disponibilidade de plantonistas para o time: %s", teamID)

	// Log da URL que será chamada para verificar disponibilidade
	if backstageDB, ok := s.db.(*BackstageDatabase); ok {
		url := fmt.Sprintf("%s/api/keninduty/oncall/current?teamId=%s", backstageDB.config.BaseURL, teamID)
		log.Printf("🌐 URL da verificação de disponibilidade: %s", url)
	}

	onCallList, err := s.db.GetCurrentOnCall(teamID, "")
	if err != nil {
		log.Printf("❌ Erro ao verificar disponibilidade: %v", err)
		return false, fmt.Errorf("erro ao verificar disponibilidade: %v", err)
	}

	available := len(onCallList) > 0
	log.Printf("📊 Disponibilidade de plantonistas para time %s: %t (%d plantonistas)", teamID, available, len(onCallList))

	return available, nil
}
