package handlers

import (
	"fmt"
	"keninDuty/models"
	"keninDuty/services"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// ProviderConfig configuração de provider
type ProviderConfig struct {
	NewRelic *NewRelicConfig `json:"newRelic,omitempty"`
	DataDog  *DataDogConfig  `json:"dataDog,omitempty"`
	Grafana  *GrafanaConfig  `json:"grafana,omitempty"`
}

type NewRelicConfig struct {
	AccountID      string `json:"accountId"`
	APIKey         string `json:"apiKey"`
	PolicyID       string `json:"policyId,omitempty"`
	ConditionName  string `json:"conditionName,omitempty"`
	ConditionQuery string `json:"conditionQuery,omitempty"`
	Threshold      int    `json:"threshold,omitempty"`
	Duration       int    `json:"duration,omitempty"`
}

type DataDogConfig struct {
	APIKey          string `json:"apiKey"`
	AppKey          string `json:"appKey"`
	MonitorName     string `json:"monitorName,omitempty"`
	MonitorQuery    string `json:"monitorQuery,omitempty"`
	Threshold       int    `json:"threshold,omitempty"`
	EvaluationDelay int    `json:"evaluationDelay,omitempty"`
}

type GrafanaConfig struct {
	URL            string `json:"url"`
	APIKey         string `json:"apiKey"`
	DashboardID    string `json:"dashboardId,omitempty"`
	PanelID        string `json:"panelId,omitempty"`
	RuleName       string `json:"ruleName,omitempty"`
	RuleQuery      string `json:"ruleQuery,omitempty"`
	Threshold      int    `json:"threshold,omitempty"`
	EvaluationTime int    `json:"evaluationTime,omitempty"`
}

// ProviderHandlers estrutura para handlers de providers
type ProviderHandlers struct {
	db            services.Database
	onCallService *services.OnCallService
}

// NewProviderHandlers cria uma nova instância dos handlers
func NewProviderHandlers(db services.Database, onCallService *services.OnCallService) *ProviderHandlers {
	return &ProviderHandlers{
		db:            db,
		onCallService: onCallService,
	}
}

// CreateProviderAlert cria um alerta no provider
func (h *ProviderHandlers) CreateProviderAlert(c *gin.Context) {
	alertID := c.Param("alertId")
	provider := c.Param("provider")

	// Buscar o alerta
	alert, err := h.db.GetAlert(alertID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "Alerta não encontrado",
		})
		return
	}

	// Verificar se o alerta tem configuração de provider
	if alert.ProviderConfig == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Alerta não possui configuração de provider",
		})
		return
	}

	var result interface{}
	var err2 error

	switch provider {
	case "newrelic":
		result, err2 = h.createNewRelicAlert(alert)
	case "datadog":
		result, err2 = h.createDataDogAlert(alert)
	case "grafana":
		result, err2 = h.createGrafanaAlert(alert)
	default:
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Provider não suportado",
		})
		return
	}

	if err2 != nil {
		log.Printf("Erro ao criar alerta no provider %s: %v", provider, err2)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   fmt.Sprintf("Erro ao criar alerta no provider: %v", err2),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    result,
		"message": fmt.Sprintf("Alerta criado com sucesso no %s", provider),
	})
}

// DeleteProviderAlert remove um alerta do provider
func (h *ProviderHandlers) DeleteProviderAlert(c *gin.Context) {
	alertID := c.Param("alertId")
	provider := c.Param("provider")

	// Buscar o alerta
	alert, err := h.db.GetAlert(alertID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "Alerta não encontrado",
		})
		return
	}

	var err2 error

	switch provider {
	case "newrelic":
		err2 = h.deleteNewRelicAlert(alert)
	case "datadog":
		err2 = h.deleteDataDogAlert(alert)
	case "grafana":
		err2 = h.deleteGrafanaAlert(alert)
	default:
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Provider não suportado",
		})
		return
	}

	if err2 != nil {
		log.Printf("Erro ao deletar alerta no provider %s: %v", provider, err2)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   fmt.Sprintf("Erro ao deletar alerta no provider: %v", err2),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": fmt.Sprintf("Alerta removido com sucesso do %s", provider),
	})
}

// TestProviderConnection testa a conexão com o provider
func (h *ProviderHandlers) TestProviderConnection(c *gin.Context) {
	provider := c.Param("provider")

	var config ProviderConfig
	if err := c.BindJSON(&config); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Configuração inválida",
		})
		return
	}

	var success bool
	var err error

	switch provider {
	case "newrelic":
		success, err = h.testNewRelicConnection(config.NewRelic)
	case "datadog":
		success, err = h.testDataDogConnection(config.DataDog)
	case "grafana":
		success, err = h.testGrafanaConnection(config.Grafana)
	default:
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Provider não suportado",
		})
		return
	}

	if err != nil {
		log.Printf("Erro ao testar conexão com %s: %v", provider, err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   fmt.Sprintf("Erro ao testar conexão: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": success,
		"message": fmt.Sprintf("Conexão com %s %s", provider, map[bool]string{true: "bem-sucedida", false: "falhou"}[success]),
	})
}

// Implementações específicas para cada provider
func (h *ProviderHandlers) createNewRelicAlert(alert *models.Alert) (interface{}, error) {
	// Implementar criação de alerta no New Relic
	// Usar a API do New Relic para criar uma condição de alerta
	log.Printf("Criando alerta no New Relic para: %s", alert.ID)

	// TODO: Implementar chamada real para API do New Relic
	return map[string]interface{}{
		"provider": "newrelic",
		"alertId":  alert.ID,
		"status":   "created",
	}, nil
}

func (h *ProviderHandlers) createDataDogAlert(alert *models.Alert) (interface{}, error) {
	// Implementar criação de alerta no DataDog
	log.Printf("Criando alerta no DataDog para: %s", alert.ID)

	// TODO: Implementar chamada real para API do DataDog
	return map[string]interface{}{
		"provider": "datadog",
		"alertId":  alert.ID,
		"status":   "created",
	}, nil
}

func (h *ProviderHandlers) createGrafanaAlert(alert *models.Alert) (interface{}, error) {
	// Implementar criação de alerta no Grafana
	log.Printf("Criando alerta no Grafana para: %s", alert.ID)

	// TODO: Implementar chamada real para API do Grafana
	return map[string]interface{}{
		"provider": "grafana",
		"alertId":  alert.ID,
		"status":   "created",
	}, nil
}

func (h *ProviderHandlers) deleteNewRelicAlert(alert *models.Alert) error {
	// Implementar remoção de alerta no New Relic
	log.Printf("Removendo alerta do New Relic para: %s", alert.ID)
	return nil
}

func (h *ProviderHandlers) deleteDataDogAlert(alert *models.Alert) error {
	// Implementar remoção de alerta no DataDog
	log.Printf("Removendo alerta do DataDog para: %s", alert.ID)
	return nil
}

func (h *ProviderHandlers) deleteGrafanaAlert(alert *models.Alert) error {
	// Implementar remoção de alerta no Grafana
	log.Printf("Removendo alerta do Grafana para: %s", alert.ID)
	return nil
}

func (h *ProviderHandlers) testNewRelicConnection(config *NewRelicConfig) (bool, error) {
	if config == nil {
		return false, fmt.Errorf("configuração do New Relic não fornecida")
	}

	// Testar conexão com New Relic
	url := fmt.Sprintf("https://api.newrelic.com/v2/accounts/%s", config.AccountID)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return false, err
	}

	req.Header.Set("X-Api-Key", config.APIKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	return resp.StatusCode == 200, nil
}

func (h *ProviderHandlers) testDataDogConnection(config *DataDogConfig) (bool, error) {
	if config == nil {
		return false, fmt.Errorf("configuração do DataDog não fornecida")
	}

	// Testar conexão com DataDog
	url := "https://api.datadoghq.com/api/v1/validate"
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return false, err
	}

	req.Header.Set("DD-API-KEY", config.APIKey)
	req.Header.Set("DD-APPLICATION-KEY", config.AppKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	return resp.StatusCode == 200, nil
}

func (h *ProviderHandlers) testGrafanaConnection(config *GrafanaConfig) (bool, error) {
	if config == nil {
		return false, fmt.Errorf("configuração do Grafana não fornecida")
	}

	// Testar conexão com Grafana
	url := fmt.Sprintf("%s/api/org", strings.TrimSuffix(config.URL, "/"))
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return false, err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", config.APIKey))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	return resp.StatusCode == 200, nil
}
