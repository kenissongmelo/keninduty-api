package services

import (
	"fmt"
	"log"
	"time"

	"keninDuty/models"
)

// SessionManager gerencia sessões de chamada com retentativas
type SessionManager struct {
	database        Database
	callProvider    CallProvider
	storageProvider StorageProvider
}

// NewSessionManager cria um novo gerenciador de sessões
func NewSessionManager(database Database, callProvider CallProvider, storageProvider StorageProvider) *SessionManager {
	return &SessionManager{
		database:        database,
		callProvider:    callProvider,
		storageProvider: storageProvider,
	}
}

// CreateSession cria uma nova sessão de chamada
func (sm *SessionManager) CreateSession(phone, message, audioURL string, alertID string) *models.CallSession {
	// Obter configuração de retry do banco de dados
	retryConfig, err := sm.database.GetRetryConfig()
	if err != nil {
		log.Printf("❌ Erro ao obter configuração de retry: %v", err)
		// Usar configuração padrão em caso de erro
		retryConfig = &RetryConfig{
			MaxRetries:  3,
			RetryDelay:  30 * time.Second,
			ShouldRetry: []string{"busy", "failed", "no-answer"},
		}
	}

	session := models.NewCallSession(phone, message, audioURL, retryConfig.MaxRetries)

	// Associar o alertID à sessão
	if alertID != "" {
		session.SetAlertID(alertID)
		log.Printf("🔗 AlertID associado à sessão: %s -> %s", session.ID, alertID)
	} else {
		log.Printf("⚠️ AlertID vazio para sessão: %s", session.ID)
	}

	err = sm.database.CreateSession(session)
	if err != nil {
		log.Printf("❌ Erro ao criar sessão no banco: %v", err)
		// Retornar a sessão mesmo com erro para não quebrar o fluxo
	} else {
		log.Printf("✅ Sessão salva no banco: %s", session.ID)
	}

	log.Printf("📋 Sessão criada: %s para %s (max tentativas: %d, alertID: %s)",
		session.ID, phone, retryConfig.MaxRetries, alertID)
	return session
}

// GetSession retorna uma sessão pelo ID
func (sm *SessionManager) GetSession(sessionID string) (*models.CallSession, bool) {
	session, err := sm.database.GetSession(sessionID)
	if err != nil {
		log.Printf("❌ Erro ao buscar sessão %s: %v", sessionID, err)
		return nil, false
	}
	log.Printf("📋 Sessão encontrada: %s (AlertID: %s)", sessionID, session.GetAlertID())
	return session, true
}

// UpdateSessionStatus atualiza o status de uma sessão
func (sm *SessionManager) UpdateSessionStatus(sessionID, callSid, status string, alertID string) error {
	session, err := sm.database.GetSession(sessionID)
	if err != nil {
		return fmt.Errorf("sessão não encontrada: %s", sessionID)
	}

	// Adicionar CallSid à sessão
	session.AddCallSid(callSid)

	// Obter configuração de retry do banco de dados
	retryConfig, err := sm.database.GetRetryConfig()
	if err != nil {
		log.Printf("❌ Erro ao obter configuração de retry: %v", err)
		// Usar configuração padrão em caso de erro
		retryConfig = &RetryConfig{
			MaxRetries:  3,
			RetryDelay:  30 * time.Second,
			ShouldRetry: []string{"busy", "failed", "no-answer"},
		}
	}

	log.Printf("📊 Sessão %s: Status atualizado para %s (tentativa %d/%d, AlertID: %s)",
		sessionID, status, session.GetRetryCount()+1, session.MaxRetries, session.GetAlertID())

	// Verificar se deve fazer retentativa
	if shouldRetry(status, retryConfig.ShouldRetry) && session.CanRetry() {
		session.IncrementRetry()
		log.Printf("🔄 Sessão %s: Agendando retentativa %d/%d em %v",
			sessionID, session.GetRetryCount(), session.MaxRetries, retryConfig.RetryDelay)

		// Salvar alterações no banco
		err = sm.database.UpdateSession(session)
		if err != nil {
			log.Printf("❌ Erro ao atualizar sessão no banco: %v", err)
		}

		// Agendar retentativa
		go sm.scheduleRetry(sessionID, retryConfig.RetryDelay, alertID)
		return nil
	}

	// Marcar como concluída ou falhada
	if status == "answered" {
		session.MarkCompleted()
		log.Printf("✅ Sessão %s: Chamada atendida na tentativa %d", sessionID, session.GetRetryCount())
	} else {
		session.MarkFailed()
		log.Printf("❌ Sessão %s: Falha após %d tentativas", sessionID, session.GetRetryCount())
	}

	// Salvar alterações no banco
	err = sm.database.UpdateSession(session)
	if err != nil {
		log.Printf("❌ Erro ao atualizar sessão no banco: %v", err)
	} else {
		log.Printf("✅ Sessão atualizada no banco: %s (Status: %s, AlertID: %s)",
			sessionID, session.GetStatus(), session.GetAlertID())
	}

	return nil
}

// shouldRetry verifica se um status deve fazer retry
func shouldRetry(status string, shouldRetryStatuses []string) bool {
	// Status válidos da Twilio: answered, no-answer, failed, busy
	validStatuses := map[string]bool{
		"answered":  true,
		"no-answer": true,
		"failed":    true,
		"busy":      true,
	}

	// Verificar se é um status válido
	if !validStatuses[status] {
		log.Printf("⚠️ Status inválido recebido: %s", status)
		return false
	}

	for _, s := range shouldRetryStatuses {
		if s == status {
			return true
		}
	}
	return false
}

// scheduleRetry agenda uma retentativa
func (sm *SessionManager) scheduleRetry(sessionID string, retryDelay time.Duration, alertID string) {
	time.Sleep(retryDelay)

	session, err := sm.database.GetSession(sessionID)
	if err != nil {
		log.Printf("❌ Sessão %s: Não encontrada para retentativa", sessionID)
		return
	}

	if !session.CanRetry() {
		log.Printf("❌ Sessão %s: Não pode mais fazer retentativa", sessionID)
		// Deletar o áudio quando não puder mais fazer retentativas
		if session.AudioURL != "" {
			go sm.deleteAudioFromBucket(session.AudioURL)
		}
		return
	}

	log.Printf("🔄 Sessão %s: Executando retentativa %d/%d",
		sessionID, session.GetRetryCount(), session.MaxRetries)

	// Fazer a nova chamada
	log.Printf("📞 Sessão %s: Fazendo nova chamada para %s", sessionID, session.Phone)

	callSid, err := sm.callProvider.MakeCallWithSessionAndAlertID(session.Phone, session.AudioURL, sessionID, session.GetAlertID())
	if err != nil {
		log.Printf("❌ Sessão %s: Erro ao fazer retentativa: %v", sessionID, err)
		return
	}

	// Adicionar CallSid à sessão e salvar no banco
	session.AddCallSid(callSid)
	err = sm.database.UpdateSession(session)
	if err != nil {
		log.Printf("❌ Erro ao atualizar sessão no banco: %v", err)
	}

	log.Printf("✅ Sessão %s: Retentativa iniciada com CallSid: %s", sessionID, callSid)
}

// deleteAudioFromBucket deleta o áudio do bucket
func (sm *SessionManager) deleteAudioFromBucket(audioURL string) {
	// Deletar o arquivo do bucket usando a URL completa
	err := sm.storageProvider.DeleteAudio(audioURL)
	if err != nil {
		log.Printf("❌ Erro ao deletar áudio %s: %v", audioURL, err)
		return
	}

	log.Printf("🗑️ Áudio deletado com sucesso: %s", audioURL)
}

// GetSessionStats retorna estatísticas das sessões
func (sm *SessionManager) GetSessionStats() map[string]interface{} {
	stats, err := sm.database.GetSessionStats()
	if err != nil {
		log.Printf("❌ Erro ao buscar estatísticas: %v", err)
		// Retornar estatísticas básicas em caso de erro
		return map[string]interface{}{
			"total_sessions": 0,
			"completed":      0,
			"failed":         0,
			"pending":        0,
			"database_type":  "unknown",
			"error":          err.Error(),
		}
	}

	// Adicionar configurações do banco de dados
	retryConfig, err := sm.database.GetRetryConfig()
	if err != nil {
		log.Printf("❌ Erro ao obter configuração de retry: %v", err)
		stats["max_retries"] = 3
		stats["retry_delay"] = "30s"
	} else {
		stats["max_retries"] = retryConfig.MaxRetries
		stats["retry_delay"] = retryConfig.RetryDelay.String()
	}

	return stats
}
