package config

import (
	"os"
	"strconv"
	"time"
)

// RetryConfig configurações de retentativa
type RetryConfig struct {
	MaxRetries      int           // Número máximo de tentativas
	RetryDelay      time.Duration // Tempo entre tentativas
	RetryConditions []string      // Condições que devem gerar retentativa
}

// NewRetryConfig cria uma nova configuração de retentativa
func NewRetryConfig() *RetryConfig {
	// Configurações padrão
	maxRetries := 3
	retryDelay := 30 * time.Second

	// Tentar ler das variáveis de ambiente
	if envMaxRetries := os.Getenv("MAX_RETRIES"); envMaxRetries != "" {
		if val, err := strconv.Atoi(envMaxRetries); err == nil {
			maxRetries = val
		}
	}

	if envRetryDelay := os.Getenv("RETRY_DELAY_SECONDS"); envRetryDelay != "" {
		if val, err := strconv.Atoi(envRetryDelay); err == nil {
			retryDelay = time.Duration(val) * time.Second
		}
	}

	return &RetryConfig{
		MaxRetries: maxRetries,
		RetryDelay: retryDelay,
		RetryConditions: []string{
			"no-answer", // Não atendeu
			"busy",      // Linha ocupada
			"failed",    // Falhou
		},
	}
}

// ShouldRetry verifica se deve fazer retentativa baseado no status
func (r *RetryConfig) ShouldRetry(status string) bool {
	for _, condition := range r.RetryConditions {
		if status == condition {
			return true
		}
	}
	return false
}
