package services

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
)

// DatabaseFactory factory para criar instâncias de banco de dados
type DatabaseFactory struct{}

// NewDatabaseFactory cria uma nova instância do factory
func NewDatabaseFactory() *DatabaseFactory {
	return &DatabaseFactory{}
}

// CreateDatabase cria uma instância de banco de dados baseado na configuração
func (f *DatabaseFactory) CreateDatabase() (Database, error) {
	dbType := os.Getenv("KENINDUTY_DATABASE_TYPE")
	if dbType == "" {
		dbType = "memory" // padrão
	}

	log.Printf("🗄️ Database type: %s", dbType)

	switch dbType {
	case "memory":
		log.Printf("📦 Using in-memory database")
		return NewMemoryDatabase(), nil
	case "backstage":
		log.Printf("🔌 Using Backstage as database")
		backstageDB := NewBackstageDatabase()

		// Testar se o Backstage está funcionando
		if err := f.testBackstageConnection(backstageDB); err != nil {
			log.Printf("⚠️ Backstage not available: %v", err)
			log.Printf("📦 Falling back to in-memory database")
			return NewMemoryDatabase(), nil
		}

		return backstageDB, nil
	default:
		log.Printf("⚠️ Unknown database type '%s', falling back to memory", dbType)
		return NewMemoryDatabase(), nil
	}
}

// testBackstageConnection testa se o Backstage está funcionando
func (f *DatabaseFactory) testBackstageConnection(db *BackstageDatabase) error {
	// Tentar fazer uma requisição simples para testar a conexão
	url := fmt.Sprintf("%s/api/keninduty/health", db.config.BaseURL)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("error creating test request: %v", err)
	}

	req.Header.Set("User-Agent", "KeninDuty-Go/1.0")

	resp, err := db.client.Do(req)
	if err != nil {
		return fmt.Errorf("error testing backstage connection: %v", err)
	}
	defer resp.Body.Close()

	// Verificar se a resposta é JSON
	contentType := resp.Header.Get("Content-Type")
	if contentType != "" && !strings.Contains(contentType, "application/json") {
		return fmt.Errorf("backstage plugin not configured - received %s instead of JSON", contentType)
	}

	return nil
}

// GetDatabaseType retorna o tipo de banco de dados configurado
func (f *DatabaseFactory) GetDatabaseType() string {
	dbType := os.Getenv("KENINDUTY_DATABASE_TYPE")
	if dbType == "" {
		return "memory"
	}
	return dbType
}

// IsBackstageEnabled verifica se o Backstage está habilitado como banco de dados
func (f *DatabaseFactory) IsBackstageEnabled() bool {
	return f.GetDatabaseType() == "backstage"
}
