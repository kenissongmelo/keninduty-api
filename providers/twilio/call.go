package twilio

import (
	"fmt"
	"log"
	"strings"

	"github.com/twilio/twilio-go"
	openapi "github.com/twilio/twilio-go/rest/api/v2010"
)

// CallProvider implementa CallProvider usando Twilio
type CallProvider struct {
	client     *twilio.RestClient
	fromNumber string
	ngrokURL   string
	accountSid string
}

// NewCallProvider cria uma nova instância do Twilio Call Provider
func NewCallProvider(accountSid, authToken, fromNumber, ngrokURL string) *CallProvider {
	// Log de debug para verificar as credenciais
	log.Printf("🔑 Configurando Twilio Provider:")
	log.Printf("   Account SID: %s", maskSensitiveData(accountSid))
	log.Printf("   Auth Token: %s", maskSensitiveData(authToken))
	log.Printf("   From Number: %s", fromNumber)
	log.Printf("   Ngrok URL: %s", ngrokURL)

	client := twilio.NewRestClientWithParams(twilio.ClientParams{
		Username: accountSid,
		Password: authToken,
	})

	return &CallProvider{
		client:     client,
		fromNumber: fromNumber,
		ngrokURL:   ngrokURL,
		accountSid: accountSid,
	}
}

// maskSensitiveData mascara dados sensíveis para log
func maskSensitiveData(data string) string {
	if len(data) <= 8 {
		return "***"
	}
	return data[:4] + "..." + data[len(data)-4:]
}

// MakeCall faz uma chamada via Twilio
func (t *CallProvider) MakeCall(phone, audioURL string) (string, error) {
	return t.MakeCallWithSession(phone, audioURL, "")
}

// MakeCallWithSession faz uma chamada via Twilio com sessionID
func (t *CallProvider) MakeCallWithSession(phone, audioURL, sessionID string) (string, error) {
	return t.MakeCallWithSessionAndAlertID(phone, audioURL, sessionID, "")
}

// MakeCallWithSessionAndAlertID faz uma chamada via Twilio com sessionID e alertID
func (t *CallProvider) MakeCallWithSessionAndAlertID(phone, audioURL, sessionID, alertID string) (string, error) {
	// URL do endpoint TwiML com parâmetro do áudio
	twimlURL := fmt.Sprintf("%s/twiml?audio_url=%s", t.ngrokURL, audioURL)

	// URL do webhook de status com parâmetros
	statusURL := fmt.Sprintf("%s/status?audio_url=%s", t.ngrokURL, audioURL)
	if sessionID != "" {
		statusURL += fmt.Sprintf("&session_id=%s", sessionID)
	}
	if alertID != "" {
		statusURL += fmt.Sprintf("&alert_id=%s", alertID)
	}

	log.Printf("🔧 Construindo URL do webhook de status:")
	log.Printf("   Base URL: %s", t.ngrokURL)
	log.Printf("   Audio URL: %s", audioURL)
	log.Printf("   Session ID: %s", sessionID)
	log.Printf("   Alert ID: %s", alertID)
	log.Printf("   URL Final: %s", statusURL)

	// Verificar se a URL base é válida
	if t.ngrokURL == "" {
		return "", fmt.Errorf("NGROK_URL não configurado")
	}

	if !strings.HasPrefix(t.ngrokURL, "http") {
		return "", fmt.Errorf("NGROK_URL deve começar com http:// ou https://")
	}

	params := &openapi.CreateCallParams{}
	params.SetTo(phone)
	params.SetFrom(t.fromNumber)
	params.SetUrl(twimlURL)
	params.SetStatusCallback(statusURL)
	// Status válidos da Twilio: initiated, ringing, answered, no-answer, failed, busy, completed
	params.SetStatusCallbackEvent([]string{"initiated", "ringing", "answered", "no-answer", "failed", "busy", "completed"})

	log.Printf("📞 Iniciando chamada para %s", phone)
	log.Printf("🔗 TwiML URL: %s", twimlURL)
	log.Printf("📊 Status Callback URL: %s", statusURL)
	log.Printf("📋 Status events configurados: initiated, ringing, answered, no-answer, failed, busy, completed")

	resp, err := t.client.Api.CreateCall(params)
	if err != nil {
		log.Printf("❌ Erro ao criar chamada na Twilio: %v", err)
		log.Printf("📋 Parâmetros da chamada:")
		log.Printf("   To: %s", phone)
		log.Printf("   From: %s", t.fromNumber)
		log.Printf("   URL: %s", twimlURL)
		log.Printf("   StatusCallback: %s", statusURL)
		return "", fmt.Errorf("erro ao iniciar chamada: %v", err)
	}

	log.Printf("✅ Chamada iniciada com sucesso - CallSid: %s", *resp.Sid)
	log.Printf("📋 Detalhes da chamada criada:")
	log.Printf("   CallSid: %s", *resp.Sid)
	log.Printf("   Status: %s", *resp.Status)
	log.Printf("   Direction: %s", *resp.Direction)
	log.Printf("   Webhook URL: %s", statusURL)
	return *resp.Sid, nil
}
