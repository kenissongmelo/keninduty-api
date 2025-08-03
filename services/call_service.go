package services

import (
	"fmt"
	"keninDuty/models"
	"log"
	"time"
)

// TTSProvider define o contrato para serviços de Text-to-Speech
type TTSProvider interface {
	GenerateAudio(text string) ([]byte, error)
}

// CallProvider define o contrato para serviços de chamadas telefônicas
type CallProvider interface {
	MakeCall(phone, audioURL string) (string, error)
	MakeCallWithSession(phone, audioURL, sessionID string) (string, error)
	MakeCallWithSessionAndAlertID(phone, audioURL, sessionID, alertID string) (string, error)
}

// StorageProvider define o contrato para serviços de armazenamento
type StorageProvider interface {
	UploadAudio(audioData []byte, filename string) (string, error)
	DeleteAudio(audioURL string) error
}

// CallResult representa o resultado de uma chamada
type CallResult struct {
	CallSid    string `json:"call_sid"`
	AudioURL   string `json:"audio_url"`
	Success    bool   `json:"success"`
	Message    string `json:"message"`
	SessionID  string `json:"session_id"`
	RetryCount int    `json:"retry_count"`
}

// CallServiceImpl implementa CallService orquestrando os providers
type CallServiceImpl struct {
	ttsProvider     TTSProvider
	storageProvider StorageProvider
	callProvider    CallProvider
	sessionManager  *SessionManager
}

// NewCallService cria uma nova instância do serviço de chamadas
func NewCallService(
	ttsProvider TTSProvider,
	storageProvider StorageProvider,
	callProvider CallProvider,
	sessionManager *SessionManager,
) *CallServiceImpl {
	return &CallServiceImpl{
		ttsProvider:     ttsProvider,
		storageProvider: storageProvider,
		callProvider:    callProvider,
		sessionManager:  sessionManager,
	}
}

// MakeCallWithTTS executa o fluxo completo: TTS -> Storage -> Call com retentativas
func (c *CallServiceImpl) MakeCallWithTTS(phone, message string, alertID string) (*CallResult, error) {
	log.Printf("🚀 Iniciando processo de chamada com TTS e retentativas")
	log.Printf("📱 Telefone: %s", phone)
	log.Printf("💬 Mensagem: %s", message)
	if alertID != "" {
		log.Printf("🚨 AlertID: %s", alertID)
	}

	// 1. Gerar áudio usando TTS
	log.Printf("🎵 Gerando áudio...")
	audioData, err := c.ttsProvider.GenerateAudio(message)
	if err != nil {
		return nil, fmt.Errorf("erro ao gerar áudio: %v", err)
	}

	// 2. Upload do áudio para storage
	log.Printf("📤 Fazendo upload do áudio...")
	audioURL, err := c.storageProvider.UploadAudio(audioData, "")
	if err != nil {
		return nil, fmt.Errorf("erro ao fazer upload do áudio: %v", err)
	}

	// 3. Criar sessão de chamada com alertID
	session := c.sessionManager.CreateSession(phone, message, audioURL, alertID)

	// 4. Aguardar um pouco para garantir que o arquivo está disponível
	log.Printf("⏳ Aguardando disponibilidade do arquivo...")
	time.Sleep(2 * time.Second)

	// 5. Fazer a primeira chamada
	log.Printf("📞 Iniciando primeira chamada...")
	callSid, err := c.callProvider.MakeCallWithSessionAndAlertID(phone, audioURL, session.ID, alertID)
	if err != nil {
		return nil, fmt.Errorf("erro ao fazer chamada: %v", err)
	}

	// 6. Adicionar CallSid à sessão
	session.AddCallSid(callSid)

	log.Printf("✅ Processo iniciado com sucesso! Sessão: %s", session.ID)

	return &CallResult{
		CallSid:    callSid,
		AudioURL:   audioURL,
		Success:    true,
		Message:    "Chamada iniciada com sucesso",
		SessionID:  session.ID,
		RetryCount: 0,
	}, nil
}

// GetSessionStats retorna estatísticas das sessões
func (c *CallServiceImpl) GetSessionStats() map[string]interface{} {
	return c.sessionManager.GetSessionStats()
}

// GetSession retorna uma sessão específica
func (c *CallServiceImpl) GetSession(sessionID string) (*models.CallSession, bool) {
	return c.sessionManager.GetSession(sessionID)
}

// UpdateSessionStatus atualiza o status de uma sessão
func (c *CallServiceImpl) UpdateSessionStatus(sessionID, callSid, status string, alertID string) error {
	return c.sessionManager.UpdateSessionStatus(sessionID, callSid, status, alertID)
}

// GetCallProvider retorna o call provider para acesso direto
func (c *CallServiceImpl) GetCallProvider() CallProvider {
	return c.callProvider
}
