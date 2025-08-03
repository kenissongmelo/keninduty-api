package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"keninDuty/models"
	google "keninDuty/providers/google"
	twilio "keninDuty/providers/twilio"
	"keninDuty/services"

	_ "keninDuty/docs"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title KeninDuty API
// @version 1.0
// @description API para chamadas automáticas usando Google Cloud TTS e Twilio.
// @host localhost:8080
// @BasePath /

var (
	callService   *services.CallServiceImpl
	onCallService *services.OnCallService
	database      services.Database
	serverPort    string
)

// --- INÍCIO: Structs dos webhooks dos providers ---
type NewRelicWebhook struct {
	AccountID     int    `json:"account_id"`
	AccountName   string `json:"account_name"`
	ConditionID   int    `json:"condition_id"`
	ConditionName string `json:"condition_name"`
	CurrentState  string `json:"current_state"`
	Details       string `json:"details"`
	EventType     string `json:"event_type"`
	IncidentID    int    `json:"incident_id"`
	IncidentURL   string `json:"incident_url"`
	Owner         string `json:"owner"`
	PolicyID      int    `json:"policy_id"`
	PolicyName    string `json:"policy_name"`
	RunbookURL    string `json:"runbook_url"`
	Severity      string `json:"severity"`
	Targets       []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Type string `json:"type"`
	} `json:"targets"`
	Timestamp int64 `json:"timestamp"`
}

type DataDogWebhook struct {
	Title       string `json:"title"`
	Text        string `json:"text"`
	DateCreated int64  `json:"date_created"`
	Org         struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"org"`
	ID       int      `json:"id"`
	Status   string   `json:"status"`
	Severity string   `json:"severity"`
	Tags     []string `json:"tags"`
	URL      string   `json:"url"`
}

type GrafanaWebhook struct {
	Title       string `json:"title"`
	Message     string `json:"message"`
	RuleID      int    `json:"ruleId"`
	RuleName    string `json:"ruleName"`
	State       string `json:"state"`
	EvalMatches []struct {
		Value  float64           `json:"value"`
		Metric string            `json:"metric"`
		Tags   map[string]string `json:"tags"`
	} `json:"evalMatches"`
	OrgID       int               `json:"orgId"`
	DashboardID int               `json:"dashboardId"`
	PanelID     int               `json:"panelId"`
	Tags        map[string]string `json:"tags"`
	Time        int64             `json:"time"`
}

// CallStatusCallbackPayload representa o payload do callback de status

// --- FIM: Structs dos webhooks dos providers ---

func init() {
	// Configurar variáveis de ambiente padrão
	os.Setenv("MAX_RETRIES", "3")
	os.Setenv("RETRY_DELAY_SECONDS", "30")

	// Configurar Google Cloud se não estiver definido
	if os.Getenv("GOOGLE_CLOUD_BUCKET") == "" {
		os.Setenv("GOOGLE_CLOUD_BUCKET", "keninduty")
	}
	if os.Getenv("GOOGLE_CLOUD_PROJECT") == "" {
		os.Setenv("GOOGLE_CLOUD_PROJECT", "beta-teste")
	}
	if os.Getenv("GOOGLE_APPLICATION_CREDENTIALS") == "" {
		os.Setenv("GOOGLE_APPLICATION_CREDENTIALS", "service-account.json")
	}

	serverPort = os.Getenv("SERVER_PORT")
	if serverPort == "" {
		serverPort = "8080"
	}

	// Inicializar providers
	initProviders()

	log.Printf("🔌 Server Port: %s", serverPort)
	log.Printf("📞 Número Twilio: %s", os.Getenv("TWILIO_PHONE_NUMBER"))
	log.Printf("☁️ Google Cloud Project: %s", os.Getenv("GOOGLE_CLOUD_PROJECT"))
	log.Printf("🪣 Google Cloud Bucket: %s", os.Getenv("GOOGLE_CLOUD_BUCKET"))

	// Log das variáveis do Twilio
	log.Printf("🔑 Variáveis do Twilio:")
	log.Printf("   TWILIO_ACCOUNT_SID: %s", maskSensitiveData(os.Getenv("TWILIO_ACCOUNT_SID")))
	log.Printf("   TWILIO_AUTH_TOKEN: %s", maskSensitiveData(os.Getenv("TWILIO_AUTH_TOKEN")))
	log.Printf("   TWILIO_PHONE_NUMBER: %s", os.Getenv("TWILIO_PHONE_NUMBER"))
	log.Printf("   NGROK_URL: %s", os.Getenv("NGROK_URL"))

	// Verificar se NGROK_URL está configurado
	if os.Getenv("NGROK_URL") == "" {
		log.Printf("⚠️ NGROK_URL não está configurado! O webhook da Twilio não funcionará.")
		log.Printf("💡 Configure a variável NGROK_URL com a URL do ngrok (ex: https://abc123.ngrok.io)")
	} else {
		log.Printf("✅ NGROK_URL configurado: %s", os.Getenv("NGROK_URL"))
		log.Printf("📞 Webhook de status será enviado para: %s/status", os.Getenv("NGROK_URL"))
		log.Printf("🎵 TwiML será servido em: %s/twiml", os.Getenv("NGROK_URL"))
	}
}

func initProviders() {
	var err error
	var ttsProvider *google.TTSProvider
	var storageProvider *google.StorageProvider

	// Inicializar Google TTS Provider
	ttsProvider, err = google.NewTTSProvider("service-account.json")
	if err != nil {
		log.Fatalf("Erro ao inicializar Google TTS: %v", err)
	}

	// Inicializar Google Storage Provider
	storageProvider, err = google.NewStorageProvider("service-account.json", os.Getenv("GOOGLE_CLOUD_BUCKET"))
	if err != nil {
		log.Fatalf("Erro ao inicializar Google Storage: %v", err)
	}

	// Inicializar Twilio Call Provider
	ngrokURL := os.Getenv("NGROK_URL")
	if ngrokURL == "" {
		// Se NGROK_URL não estiver configurado, usar localhost
		ngrokURL = fmt.Sprintf("http://localhost:%s", serverPort)
		log.Printf("⚠️ NGROK_URL não configurado, usando localhost: %s", ngrokURL)
		log.Printf("⚠️ ATENÇÃO: Webhooks da Twilio só funcionarão se o ngrok estiver rodando!")
	} else {
		log.Printf("✅ NGROK_URL configurado: %s", ngrokURL)
	}

	callProvider := twilio.NewCallProvider(
		os.Getenv("TWILIO_ACCOUNT_SID"),
		os.Getenv("TWILIO_AUTH_TOKEN"),
		os.Getenv("TWILIO_PHONE_NUMBER"),
		ngrokURL,
	)

	// Inicializar database usando factory
	databaseFactory := services.NewDatabaseFactory()
	database, err = databaseFactory.CreateDatabase()
	if err != nil {
		log.Fatalf("Erro ao criar database: %v", err)
	}

	// Adicionar dados de exemplo para teste (apenas se for memory database)
	if databaseFactory.GetDatabaseType() == "memory" {
		setupExampleData(database)
	}

	// Inicializar Session Manager
	sessionManager := services.NewSessionManager(database, callProvider, storageProvider)

	// Inicializar Call Service
	callService = services.NewCallService(ttsProvider, storageProvider, callProvider, sessionManager)

	// Inicializar OnCall Service
	onCallService = services.NewOnCallService(database, callService)
}

func main() {
	router := gin.Default()

	// Configurar CORS
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Requested-With"}
	router.Use(cors.New(config))

	// Swagger UI
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// @Summary Faz uma chamada automática
	// @Description Gera áudio com TTS, faz upload para o bucket e liga para o número informado.
	// @Tags Call
	// @Accept json
	// @Produce json
	// @Param call body CallRequest true "Dados da chamada"
	// @Success 200 {object} services.CallResult
	// @Failure 400 {object} map[string]interface{}
	// @Failure 500 {object} map[string]interface{}
	// @Router /call [post]
	router.POST("/call", handleCallRequest)

	// @Summary Gera TwiML dinâmico
	// @Description Retorna TwiML para tocar o áudio informado na URL
	// @Tags TwiML
	// @Produce xml
	// @Param audio_url query string true "URL do áudio no bucket"
	// @Success 200 {string} string "TwiML XML"
	// @Failure 400 {string} string
	// @Router /twiml [get]
	router.GET("/twiml", handleTwiMLRequest)
	// @Router /twiml [post]
	router.POST("/twiml", handleTwiMLRequest)

	// @Summary Webhook de status da chamada
	// @Description Recebe notificações de status da Twilio
	// @Tags Webhook
	// @Accept x-www-form-urlencoded
	// @Produce plain
	// @Param CallStatus formData string true "Status da chamada"
	// @Param CallSid formData string true "SID da chamada"
	// @Param session_id query string false "ID da sessão"
	// @Param audio_url query string false "URL do áudio"
	// @Success 200 {string} string ""
	// @Router /status [post]
	router.POST("/status", handleCallStatus)

	// @Summary Estatísticas das sessões
	// @Description Retorna estatísticas agregadas das sessões de chamada
	// @Tags Sessão
	// @Produce json
	// @Success 200 {object} map[string]interface{}
	// @Router /stats [get]
	router.GET("/stats", handleGetStats)

	// @Summary Consulta uma sessão específica
	// @Description Retorna detalhes de uma sessão
	// @Tags Sessão
	// @Produce json
	// @Param id path string true "ID da sessão"
	// @Success 200 {object} map[string]interface{}
	// @Failure 404 {object} map[string]interface{}
	// @Router /session/{id} [get]
	router.GET("/session/:id", handleGetSession)

	// Estruturas para webhooks dos providers

	// Handler para webhook do New Relic
	// @Summary Recebe alerta do New Relic
	// @Description Recebe alerta do New Relic, consulta quem está de plantão e realiza a ligação
	// @Tags Webhook
	// @Accept json
	// @Produce json
	// @Router /webhook/newrelic [post]
	router.POST("/webhook/newrelic", handleNewRelicWebhook)

	// Handler para webhook do DataDog
	// @Summary Recebe alerta do DataDog
	// @Description Recebe alerta do DataDog, consulta quem está de plantão e realiza a ligação
	// @Tags Webhook
	// @Accept json
	// @Produce json
	// @Router /webhook/datadog [post]
	router.POST("/webhook/datadog", handleDataDogWebhook)

	// Handler para webhook do Grafana
	// @Summary Recebe alerta do Grafana
	// @Description Recebe alerta do Grafana, consulta quem está de plantão e realiza a ligação
	// @Tags Webhook
	// @Accept json
	// @Produce json
	// @Router /webhook/grafana [post]
	router.POST("/webhook/grafana", handleGrafanaWebhook)

	// @Summary Teste do webhook de status
	// @Description Endpoint de teste para verificar se o webhook está funcionando
	// @Tags Teste
	// @Accept x-www-form-urlencoded
	// @Produce plain
	// @Success 200 {string} string "OK"
	// @Router /test-webhook [post]
	router.POST("/test-webhook", func(c *gin.Context) {
		log.Printf("🧪 TESTE: Webhook de teste chamado!")
		log.Printf("📋 Headers: %v", c.Request.Header)
		log.Printf("📋 Body: %v", c.Request.PostForm)
		c.String(http.StatusOK, "Webhook funcionando!")
	})

	log.Printf("🚀 Servidor rodando na porta %s...", serverPort)
	log.Printf("📚 Swagger UI disponível em: http://localhost:%s/swagger/index.html", serverPort)
	log.Printf("📞 Webhook de status disponível em: http://localhost:%s/status", serverPort)
	log.Printf("🎵 TwiML disponível em: http://localhost:%s/twiml", serverPort)
	router.Run(":" + serverPort)
}

// maskSensitiveData mascara dados sensíveis para log
func maskSensitiveData(data string) string {
	if len(data) <= 8 {
		return "***"
	}
	return data[:4] + "..." + data[len(data)-4:]
}

type CallRequest struct {
	Phone   string `json:"phone" binding:"required"`
	Message string `json:"message" binding:"required"`
}

// @Summary Faz uma chamada automática
// @Description Gera áudio com TTS, faz upload para o bucket e liga para o número informado.
// @Tags Call
// @Accept json
// @Produce json
// @Param call body CallRequest true "Dados da chamada"
// @Success 200 {object} services.CallResult
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /call [post]
func handleCallRequest(c *gin.Context) {
	var request CallRequest
	if err := c.BindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Payload inválido: " + err.Error(),
		})
		return
	}

	// Usar o serviço para fazer a chamada
	result, err := callService.MakeCallWithTTS(request.Phone, request.Message, "")
	if err != nil {
		log.Printf("Erro ao fazer chamada: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Falha ao fazer chamada: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

// @Summary Gera TwiML dinâmico
// @Description Retorna TwiML para tocar o áudio informado na URL
// @Tags TwiML
// @Produce xml
// @Param audio_url query string true "URL do áudio no bucket"
// @Success 200 {string} string "TwiML XML"
// @Failure 400 {string} string
// @Router /twiml [get]
func handleTwiMLRequest(c *gin.Context) {
	audioURL := c.Query("audio_url")
	if audioURL == "" {
		log.Printf("❌ TwiML: Parâmetro audio_url é obrigatório")
		c.String(http.StatusBadRequest, "Parâmetro audio_url é obrigatório")
		return
	}

	log.Printf("🎵 TwiML: Gerando TwiML para áudio: %s", audioURL)

	// Gerar TwiML para tocar o áudio
	twiml := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<Response>
    <Play>%s</Play>
    <Hangup/>
</Response>`, audioURL)

	log.Printf("📄 TwiML: XML gerado: %s", twiml)

	c.Header("Content-Type", "application/xml")
	c.String(http.StatusOK, twiml)
	log.Printf("✅ TwiML: Resposta enviada com sucesso")
}

// @Summary Webhook de status da chamada
// @Description Recebe notificações de status da Twilio
// @Tags Webhook
// @Accept x-www-form-urlencoded
// @Produce plain
// @Param CallStatus formData string true "Status da chamada"
// @Param CallSid formData string true "SID da chamada"
// @Param session_id query string false "ID da sessão"
// @Param audio_url query string false "URL do áudio"
// @Success 200 {string} string ""
// @Router /status [post]
func handleCallStatus(c *gin.Context) {
	log.Printf("🎯 ========================================")
	log.Printf("🎯 WEBHOOK DE STATUS CHAMADO!")
	log.Printf("🎯 ========================================")
	log.Printf("🎯 handleCallStatus: Função chamada - Method: %s, URL: %s", c.Request.Method, c.Request.URL.String())

	// Receber dados do webhook da Twilio
	callStatus := c.PostForm("CallStatus")
	callDuration := c.PostForm("CallDuration")
	answeredBy := c.PostForm("AnsweredBy")
	callSid := c.PostForm("CallSid")
	sessionID := c.Query("session_id") // Pegar da query string
	audioURL := c.Query("audio_url")   // Pegar da query string
	alertID := c.Query("alert_id")     // Pegar alertID da query string

	// Log detalhado de todos os dados recebidos
	log.Printf("📞 Webhook de status recebido:")
	log.Printf("   Status: %s", callStatus)
	log.Printf("   CallSid: %s", callSid)
	log.Printf("   Duration: %s", callDuration)
	log.Printf("   AnsweredBy: %s", answeredBy)
	log.Printf("   SessionID: %s", sessionID)
	log.Printf("   AlertID: %s", alertID)
	log.Printf("   AudioURL: %s", audioURL)

	// Log de todos os parâmetros POST para debug
	log.Printf("📋 Todos os parâmetros POST:")
	for key, values := range c.Request.PostForm {
		log.Printf("   %s: %v", key, values)
	}

	// Se temos sessionID, atualizar o status da sessão
	if sessionID != "" {
		// Se não temos alertID na query, tentar buscar da sessão
		if alertID == "" {
			session, exists := callService.GetSession(sessionID)
			if exists && session != nil {
				alertID = session.GetAlertID()
				log.Printf("📋 AlertID recuperado da sessão: %s", alertID)
			} else {
				log.Printf("⚠️ Sessão não encontrada: %s", sessionID)
			}
		}

		if err := callService.UpdateSessionStatus(sessionID, callSid, callStatus, alertID); err != nil {
			log.Printf("❌ Erro ao atualizar status da sessão %s: %v", sessionID, err)
		}
	} else {
		log.Printf("⚠️ SessionID não fornecido no webhook")
	}

	// Verificar se é um status final que precisa de decisão
	isFinalStatus := false
	switch callStatus {
	case "answered":
		log.Printf("✅ RESULTADO: Chamada ATENDIDA por %s", answeredBy)
		isFinalStatus = true
		// Deletar o áudio apenas quando for atendida
		if audioURL != "" {
			log.Printf("🗑️ Deletando áudio após chamada atendida: %s", audioURL)
			go deleteAudioFromBucket(audioURL)
		}
	case "busy":
		log.Printf("📞 RESULTADO: Linha OCUPADA")
		isFinalStatus = true
	case "failed":
		log.Printf("❌ RESULTADO: Chamada FALHOU")
		isFinalStatus = true
	case "no-answer":
		log.Printf("📞 RESULTADO: NÃO ATENDIDA")
		isFinalStatus = true
	case "completed":
		log.Printf("✅ RESULTADO: Chamada COMPLETADA (mapeando para 'answered')")
		isFinalStatus = true
		// Mapear "completed" para "answered" para a API do Backstage
		callStatus = "answered"
		// Deletar o áudio quando completada
		if audioURL != "" {
			log.Printf("🗑️ Deletando áudio após chamada completada: %s", audioURL)
			go deleteAudioFromBucket(audioURL)
		}
	default:
		// Log de todos os status para debug
		log.Printf("📋 Status recebido: %s (não é final)", callStatus)
	}

	// Chamar API de call-status apenas para resultados finais
	if isFinalStatus {
		log.Printf("📤 Chamando API de call-status para decisão: %s", callStatus)
		log.Printf("📋 Parâmetros: callSid=%s, sessionID=%s, alertID=%s", callSid, sessionID, alertID)

		// Garantir que temos um alertID válido
		if alertID == "" {
			log.Printf("⚠️ AlertID vazio - tentando recuperar da sessão")
			if sessionID != "" {
				if session, exists := callService.GetSession(sessionID); exists && session != nil {
					alertID = session.GetAlertID()
					log.Printf("📋 AlertID recuperado da sessão: %s", alertID)
				}
			}
		}

		// Chamar a API mesmo se alertID estiver vazio (para debug)
		log.Printf("🚀 Iniciando callStatusAPI em goroutine...")
		go callStatusAPI(callSid, callStatus, callDuration, sessionID, alertID)
	} else {
		log.Printf("⏳ Status não é final, não chamando API de call-status")
	}

	// Retornar resposta vazia (Twilio espera isso)
	c.String(http.StatusOK, "")
	log.Printf("🏁 handleCallStatus finalizada - Status processado: %s, isFinalStatus: %t", callStatus, isFinalStatus)
}

func deleteAudioFromBucket(audioURL string) {
	log.Printf("🗑️ Iniciando deleção do áudio: %s", audioURL)

	// Usar o storage provider para deletar
	storageProvider, err := google.NewStorageProvider("service-account.json", os.Getenv("GOOGLE_CLOUD_BUCKET"))
	if err != nil {
		log.Printf("❌ Erro ao criar storage provider para deletar: %v", err)
		return
	}

	if err := storageProvider.DeleteAudio(audioURL); err != nil {
		log.Printf("❌ Erro ao deletar áudio: %v", err)
		return
	}

	log.Printf("✅ Áudio deletado com sucesso: %s", audioURL)
}

// @Summary Estatísticas das sessões
// @Description Retorna estatísticas agregadas das sessões de chamada
// @Tags Sessão
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /stats [get]
func handleGetStats(c *gin.Context) {
	stats := callService.GetSessionStats()
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"stats":   stats,
	})
}

// @Summary Consulta uma sessão específica
// @Description Retorna detalhes de uma sessão
// @Tags Sessão
// @Produce json
// @Param id path string true "ID da sessão"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /session/{id} [get]
func handleGetSession(c *gin.Context) {
	sessionID := c.Param("id")
	session, exists := callService.GetSession(sessionID)

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "Sessão não encontrada",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"session": session,
	})
}

// Handler para webhook do New Relic
// @Summary Recebe alerta do New Relic
// @Description Recebe alerta do New Relic, consulta quem está de plantão e realiza a ligação
// @Tags Webhook
// @Accept json
// @Produce json
// @Router /webhook/newrelic [post]
func handleNewRelicWebhook(c *gin.Context) {
	var payload NewRelicWebhook
	if err := c.BindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	// Usar o campo 'owner' como o time para buscar plantonistas
	teamID := payload.Owner
	if teamID == "" {
		teamID = "default"
	}

	log.Printf("🚨 Processando alerta New Relic para o time: %s", teamID)

	// Criar um alerta para rastrear esta notificação
	alert := &models.Alert{
		ID:         fmt.Sprintf("newrelic-%d-%d", payload.IncidentID, payload.Timestamp),
		Provider:   "newrelic",
		Message:    payload.Details,
		Severity:   payload.Severity,
		Status:     "active",
		TeamID:     teamID,
		TeamName:   teamID,
		CreatedAt:  time.Now(),
		MaxRetries: 3,
	}

	// Salvar o alerta no banco
	if err := database.CreateAlert(alert); err != nil {
		log.Printf("⚠️ Erro ao criar alerta: %v", err)
	}

	// Inicializar chamada no Backstage
	initResponse, err := initCallInBackstage(teamID, alert.ID)
	if err != nil {
		log.Printf("❌ Erro ao inicializar chamada no Backstage: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success":  false,
			"error":    fmt.Sprintf("erro ao inicializar chamada: %v", err),
			"team_id":  teamID,
			"alert_id": alert.ID,
		})
		return
	}

	// Usar o primeiro membro retornado pelo Backstage
	firstMember := initResponse.Data.FirstMember
	log.Printf("📞 Primeiro membro definido pelo Backstage: %s (%s) - %s",
		firstMember.Name, firstMember.Phone, initResponse.Data.TeamName)

	msg := payload.Details
	if msg == "" {
		msg = payload.ConditionName
	}

	result, err := callService.MakeCallWithTTS(firstMember.Phone, msg, alert.ID)
	if err != nil {
		log.Printf("❌ Erro ao fazer chamada para plantonista: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}

	log.Printf("✅ Chamada iniciada para plantonista. Session ID: %s", result.SessionID)

	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"message":  "Alerta processado com sucesso",
		"team_id":  teamID,
		"alert_id": alert.ID,
		"call":     result,
		"oncall":   firstMember,
	})
}

// Handler para webhook do DataDog
// @Summary Recebe alerta do DataDog
// @Description Recebe alerta do DataDog, consulta quem está de plantão e realiza a ligação
// @Tags Webhook
// @Accept json
// @Produce json
// @Router /webhook/datadog [post]
func handleDataDogWebhook(c *gin.Context) {
	var payload DataDogWebhook
	if err := c.BindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	teamID := ""
	for _, tag := range payload.Tags {
		if len(tag) > 5 && tag[:5] == "team:" {
			teamID = tag[5:]
			break
		}
	}
	if teamID == "" {
		teamID = "default"
	}

	log.Printf("🚨 Processando alerta DataDog para o time: %s", teamID)

	// Criar um alerta para rastrear esta notificação
	alert := &models.Alert{
		ID:         fmt.Sprintf("datadog-%d-%d", payload.ID, payload.DateCreated),
		Provider:   "datadog",
		Message:    payload.Text,
		Severity:   payload.Severity,
		Status:     "active",
		TeamID:     teamID,
		TeamName:   teamID,
		CreatedAt:  time.Now(),
		MaxRetries: 3,
	}

	// Salvar o alerta no banco
	if err := database.CreateAlert(alert); err != nil {
		log.Printf("⚠️ Erro ao criar alerta: %v", err)
	}

	// Inicializar chamada no Backstage
	initResponse, err := initCallInBackstage(teamID, alert.ID)
	if err != nil {
		log.Printf("❌ Erro ao inicializar chamada no Backstage: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success":  false,
			"error":    fmt.Sprintf("erro ao inicializar chamada: %v", err),
			"team_id":  teamID,
			"alert_id": alert.ID,
		})
		return
	}

	// Usar o primeiro membro retornado pelo Backstage
	firstMember := initResponse.Data.FirstMember
	log.Printf("📞 Primeiro membro definido pelo Backstage: %s (%s) - %s",
		firstMember.Name, firstMember.Phone, initResponse.Data.TeamName)

	msg := payload.Text
	if msg == "" {
		msg = payload.Title
	}

	result, err := callService.MakeCallWithTTS(firstMember.Phone, msg, alert.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"team_id":  teamID,
		"alert_id": alert.ID,
		"call":     result,
		"oncall":   firstMember,
	})
}

// Handler para webhook do Grafana
// @Summary Recebe alerta do Grafana
// @Description Recebe alerta do Grafana, consulta quem está de plantão e realiza a ligação
// @Tags Webhook
// @Accept json
// @Produce json
// @Router /webhook/grafana [post]
func handleGrafanaWebhook(c *gin.Context) {
	var payload GrafanaWebhook
	if err := c.BindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	teamID := payload.RuleName
	if t, ok := payload.Tags["team"]; ok {
		teamID = t
	}
	if teamID == "" {
		teamID = "default"
	}

	log.Printf("🚨 Processando alerta Grafana para o time: %s", teamID)

	// Criar um alerta para rastrear esta notificação
	alert := &models.Alert{
		ID:         fmt.Sprintf("grafana-%d-%d", payload.RuleID, payload.Time),
		Provider:   "grafana",
		Message:    payload.Message,
		Severity:   "critical", // Grafana não tem severity, assumimos crítico
		Status:     "active",
		TeamID:     teamID,
		TeamName:   teamID,
		CreatedAt:  time.Now(),
		MaxRetries: 3,
	}

	// Salvar o alerta no banco
	if err := database.CreateAlert(alert); err != nil {
		log.Printf("⚠️ Erro ao criar alerta: %v", err)
	}

	// Inicializar chamada no Backstage
	initResponse, err := initCallInBackstage(teamID, alert.ID)
	if err != nil {
		log.Printf("❌ Erro ao inicializar chamada no Backstage: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success":  false,
			"error":    fmt.Sprintf("erro ao inicializar chamada: %v", err),
			"team_id":  teamID,
			"alert_id": alert.ID,
		})
		return
	}

	// Usar o primeiro membro retornado pelo Backstage
	firstMember := initResponse.Data.FirstMember
	log.Printf("📞 Primeiro membro definido pelo Backstage: %s (%s) - %s",
		firstMember.Name, firstMember.Phone, initResponse.Data.TeamName)

	msg := payload.Message
	if msg == "" {
		msg = payload.Title
	}

	result, err := callService.MakeCallWithTTS(firstMember.Phone, msg, alert.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"team_id":  teamID,
		"alert_id": alert.ID,
		"call":     result,
		"oncall":   firstMember,
	})
}

// setupExampleData cria dados de exemplo para teste
func setupExampleData(db services.Database) {
	log.Printf("📝 Configurando dados de exemplo...")

	// Criar time de exemplo
	team := &models.Team{
		ID:          "default",
		Name:        "Time de Produção",
		Description: "Time responsável pela infraestrutura de produção",
		Members: []models.TeamMember{
			{
				UserID:   "user1",
				UserName: "João Silva",
				Email:    "joao@empresa.com",
				Phone:    "+5511999999999",
				Role:     "oncall",
			},
			{
				UserID:   "user2",
				UserName: "Maria Santos",
				Email:    "maria@empresa.com",
				Phone:    "+5511888888888",
				Role:     "oncall",
			},
		},
	}

	if err := db.CreateTeam(team); err != nil {
		log.Printf("⚠️ Erro ao criar time de exemplo: %v", err)
	}

	// Criar schedule de exemplo
	schedule := &models.Schedule{
		ID:       "schedule1",
		Name:     "Plantão 24x7",
		TeamID:   "default",
		Timezone: "America/Sao_Paulo",
		Shifts: []models.ScheduleShift{
			{
				UserID:     "user1",
				UserName:   "João Silva",
				Phone:      "+5511999999999",
				StartTime:  "00:00",
				EndTime:    "12:00",
				DaysOfWeek: []int{1, 2, 3, 4, 5, 6, 7}, // Todos os dias
			},
			{
				UserID:     "user2",
				UserName:   "Maria Santos",
				Phone:      "+5511888888888",
				StartTime:  "12:00",
				EndTime:    "00:00",
				DaysOfWeek: []int{1, 2, 3, 4, 5, 6, 7}, // Todos os dias
			},
		},
	}

	if err := db.CreateSchedule(schedule); err != nil {
		log.Printf("⚠️ Erro ao criar schedule de exemplo: %v", err)
	}

	log.Printf("✅ Dados de exemplo configurados com sucesso")
}

// callStatusAPI chama a API de call-status para obter decisão sobre próxima ação
func callStatusAPI(callSid, callStatus, callDuration, sessionID, alertID string) {
	log.Printf("🚀 callStatusAPI iniciada - Status: %s, SessionID: %s, AlertID: %s", callStatus, sessionID, alertID)
	log.Printf("📋 Detalhes completos: callSid=%s, duration=%s", callSid, callDuration)

	// Validar se o status é aceito pela API do Backstage
	validStatuses := map[string]bool{
		"answered":  true,
		"no-answer": true,
		"failed":    true,
		"busy":      true,
		"completed": true, // Será mapeado para "answered"
	}

	if !validStatuses[callStatus] {
		log.Printf("⚠️ Status '%s' não é válido para a API do Backstage. Status válidos: answered, no-answer, failed, busy, completed", callStatus)
		log.Printf("📋 Ignorando callback para status inválido")
		return
	}

	// Mapear "completed" para "answered" para a API do Backstage
	if callStatus == "completed" {
		log.Printf("🔄 Mapeando status 'completed' para 'answered' para a API do Backstage")
		callStatus = "answered"
	}

	// Verificar se alertID está vazio
	if alertID == "" {
		log.Printf("⚠️ AlertID vazio - enviando callback com alertID vazio para debug")
		// Não retornar, continuar para enviar o callback mesmo com alertID vazio
	}

	// Converter duração para int
	duration := 0
	if callDuration != "" {
		if d, err := strconv.Atoi(callDuration); err == nil {
			duration = d
		}
	}

	// Extrair incident ID e provider do alertID
	var incidentID, provider string
	if alertID != "" {
		// Parse do alertID para extrair provider e incident ID
		// Formatos: newrelic-{incident_id}-{timestamp}, datadog-{id}-{timestamp}, grafana-{ruleId}-{time}
		parts := strings.Split(alertID, "-")
		if len(parts) >= 2 {
			provider = parts[0]
			incidentID = parts[1]
		}
	}

	// Criar payload do callback
	payload := map[string]interface{}{
		"callId":     alertID,
		"status":     callStatus,
		"duration":   duration,
		"notes":      fmt.Sprintf("Auto-callback from session: %s, alert: %s", sessionID, alertID),
		"timestamp":  time.Now().Format("2006-01-02T15:04:05Z"),
		"incidentId": incidentID,
		"provider":   provider,
	}

	log.Printf("📋 Payload criado: callId=%s, status=%s, duration=%d", alertID, callStatus, duration)

	// Serializar payload
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		log.Printf("❌ Erro ao serializar payload do callback: %v", err)
		return
	}

	// Determinar URL do callback
	callbackURL := os.Getenv("CALLBACK_URL")
	if callbackURL == "" {
		// Se não configurado, usar Backstage
		backstageURL := os.Getenv("BACKSTAGE_BASE_URL")
		if backstageURL == "" {
			backstageURL = "http://localhost:7007"
		}
		callbackURL = backstageURL + "/api/keninduty/callback/call-status"
		log.Printf("🔧 Usando URL padrão do Backstage: %s", callbackURL)
	} else {
		log.Printf("🔧 Usando CALLBACK_URL configurado: %s", callbackURL)
	}

	log.Printf("🔧 Variáveis de ambiente: CALLBACK_URL=%s, BACKSTAGE_BASE_URL=%s",
		os.Getenv("CALLBACK_URL"), os.Getenv("BACKSTAGE_BASE_URL"))

	log.Printf("📤 Enviando callback para API de call-status: %s", callbackURL)
	log.Printf("📋 Payload: %s", string(payloadBytes))
	log.Printf("🌐 Iniciando requisição HTTP POST...")

	// Fazer requisição HTTP
	resp, err := http.Post(callbackURL, "application/json", bytes.NewBuffer(payloadBytes))
	if err != nil {
		log.Printf("❌ Erro ao enviar callback: %v", err)
		log.Printf("🔍 Detalhes do erro: URL=%s, Payload=%s", callbackURL, string(payloadBytes))
		return
	}

	log.Printf("✅ Requisição HTTP enviada com sucesso - Status: %d", resp.StatusCode)
	defer resp.Body.Close()

	// Ler resposta
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("❌ Erro ao ler resposta do callback: %v", err)
		return
	}

	log.Printf("📥 Resposta do callback (status %d): %s", resp.StatusCode, string(body))

	if resp.StatusCode >= 400 {
		log.Printf("⚠️ Callback retornou erro HTTP %d", resp.StatusCode)
	} else {
		log.Printf("✅ Callback enviado com sucesso")

		// Se o callback retornou sucesso, verificar se precisa fazer nova chamada
		var callbackResponse map[string]interface{}
		if err := json.Unmarshal(body, &callbackResponse); err == nil {
			if success, ok := callbackResponse["success"].(bool); ok && success {
				if data, ok := callbackResponse["data"].(map[string]interface{}); ok {
					if nextAction, ok := data["nextAction"].(string); ok {
						if nextNumber, ok := data["nextNumber"].(string); ok && nextNumber != "" {
							// Buscar mensagem da sessão original
							var message string
							if sessionID != "" {
								if session, exists := callService.GetSession(sessionID); exists && session != nil {
									message = session.Message
								}
							}

							if message == "" {
								message = "Alerta crítico - retentativa automática"
							}

							switch nextAction {
							case "escalate":
								log.Printf("📞 Fazendo chamada de escalação para: %s", nextNumber)
								result, err := callService.MakeCallWithTTS(nextNumber, message, alertID)
								if err != nil {
									log.Printf("❌ Erro ao fazer chamada de escalação: %v", err)
								} else {
									log.Printf("✅ Chamada de escalação iniciada: %s", result.SessionID)
								}
							case "retry":
								log.Printf("🔄 Fazendo retentativa para: %s", nextNumber)
								result, err := callService.MakeCallWithTTS(nextNumber, message, alertID)
								if err != nil {
									log.Printf("❌ Erro ao fazer retentativa: %v", err)
								} else {
									log.Printf("✅ Retentativa iniciada: %s", result.SessionID)
								}
							default:
								log.Printf("📋 Ação não reconhecida: %s", nextAction)
							}
						}
					}
				}
			}
		}
	}

	log.Printf("🏁 callStatusAPI finalizada")
}

// initCallInBackstage inicializa a chamada no Backstage e retorna o primeiro membro
func initCallInBackstage(teamID, alertID string) (*CallInitResponse, error) {
	// Determinar URL do Backstage
	backstageURL := os.Getenv("BACKSTAGE_BASE_URL")
	if backstageURL == "" {
		backstageURL = "http://localhost:7007"
	}

	initURL := backstageURL + "/api/keninduty/calls/init"

	// Criar payload de inicialização
	payload := map[string]interface{}{
		"callId":  alertID,
		"teamId":  teamID,
		"alertId": alertID,
	}

	// Serializar payload
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("erro ao serializar payload: %v", err)
	}

	log.Printf("📤 Inicializando chamada no Backstage: %s", initURL)
	log.Printf("📋 Payload: %s", string(payloadBytes))

	// Fazer requisição HTTP
	resp, err := http.Post(initURL, "application/json", bytes.NewBuffer(payloadBytes))
	if err != nil {
		return nil, fmt.Errorf("erro ao fazer requisição para Backstage: %v", err)
	}
	defer resp.Body.Close()

	// Ler resposta
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("erro ao ler resposta do Backstage: %v", err)
	}

	log.Printf("📥 Resposta do Backstage (status %d): %s", resp.StatusCode, string(body))

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("Backstage retornou erro HTTP %d: %s", resp.StatusCode, string(body))
	}

	// Deserializar resposta
	var response CallInitResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("erro ao deserializar resposta do Backstage: %v", err)
	}

	if !response.Success {
		return nil, fmt.Errorf("Backstage retornou erro: %s", response.Message)
	}

	log.Printf("✅ Chamada inicializada no Backstage - Time: %s, Primeiro membro: %s (%s)",
		response.Data.TeamName, response.Data.FirstMember.Name, response.Data.FirstMember.Phone)

	return &response, nil
}

// CallInitResponse representa a resposta da inicialização de chamada no Backstage
type CallInitResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    struct {
		CallID      string `json:"callId"`
		TeamID      string `json:"teamId"`
		TeamName    string `json:"teamName"`
		FirstMember struct {
			ID    string `json:"id"`
			Name  string `json:"name"`
			Phone string `json:"phone"`
			Email string `json:"email"`
			Role  string `json:"role"`
		} `json:"firstMember"`
		MaxRetries       int `json:"maxRetries"`
		AvailableMembers int `json:"availableMembers"`
	} `json:"data"`
}
