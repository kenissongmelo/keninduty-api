package config

import (
	"log"
	"os"
)

// DatabaseConfig configuração do banco de dados
type DatabaseConfig struct {
	Type      string
	Backstage *BackstageConfig
}

// GetDatabaseConfig obtém configuração do banco de dados
func GetDatabaseConfig() *DatabaseConfig {
	dbType := os.Getenv("KENINDUTY_DATABASE_TYPE")
	if dbType == "" {
		dbType = "memory" // padrão
	}

	log.Printf("🗄️ Database configuration:")
	log.Printf("   Type: %s", dbType)

	config := &DatabaseConfig{
		Type: dbType,
	}

	if dbType == "backstage" {
		config.Backstage = GetBackstageConfig()
		log.Printf("   Backstage URL: %s", config.Backstage.BaseURL)
		log.Printf("   Backstage Enabled: %t", config.Backstage.Enabled)
	}

	return config
}

// PrintDatabaseConfig imprime a configuração atual do banco de dados
func PrintDatabaseConfig() {
	config := GetDatabaseConfig()

	log.Printf("📋 Database Configuration Summary:")
	log.Printf("   Type: %s", config.Type)

	if config.Type == "backstage" {
		log.Printf("   Backstage Integration: %t", config.Backstage.Enabled)
		if config.Backstage.Enabled {
			log.Printf("   Backstage URL: %s", config.Backstage.BaseURL)
			log.Printf("   Webhook URL: %s", config.Backstage.WebhookURL)
		}
	}
}
