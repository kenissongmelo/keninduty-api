# 🚨 KeninDuty - Sistema de Chamadas Automáticas para Alertas

![Version](https://img.shields.io/badge/version-1.0.0-blue.svg)
![Go](https://img.shields.io/badge/go-1.21+-00ADD8.svg)
![License](https://img.shields.io/badge/license-MIT-green.svg)

**KeninDuty** é um sistema automatizado de chamadas telefônicas que integra com provedores de alertas (New Relic, DataDog, Grafana) e sistemas de plantão (Backstage) para notificar automaticamente os plantonistas sobre incidentes críticos.

## 🌟 Funcionalidades

- 🚨 **Chamadas automáticas** para plantonistas via Twilio
- 🎤 **Text-to-Speech** com Google Cloud TTS em português brasileiro
- 📊 **Dashboard visual** com plugin para Backstage
- 🔔 **Webhooks** para New Relic, DataDog e Grafana
- 👥 **Gestão de times** e escalas de plantão
- 🔄 **Retry automático** com configuração personalizável
- 📱 **Interface web** moderna e responsiva

## 🏗️ Arquitetura

```
┌─────────────┐    ┌─────────────┐    ┌─────────────┐
│ New Relic   │    │  DataDog    │    │  Grafana    │
│ Webhook     │    │  Webhook    │    │  Webhook    │
└──────┬──────┘    └──────┬──────┘    └──────┬──────┘
       │                  │                  │
       └──────────────────┼──────────────────┘
                          │
              ┌─────────────▼─────────────┐
              │     KeninDuty API         │
              │  (Go + Gin + Swagger)     │
              └─────────────┬─────────────┘
                          │
              ┌─────────────▼─────────────┐
              │   Backstage Plugin        │
              │ (Consulta Plantonistas)   │
              └─────────────┬─────────────┘
                          │
              ┌─────────────▼─────────────┐
              │  Google Cloud TTS         │
              │  (Geração de Áudio)       │
              └─────────────┬─────────────┘
                          │
              ┌─────────────▼─────────────┐
              │     Twilio API            │
              │ (Chamadas Telefônicas)    │
              └───────────────────────────┘
```

## 🚀 Quick Start

### Pré-requisitos

- Go 1.21+
- Conta no Twilio
- Conta no Google Cloud (TTS + Storage)
- ngrok (para desenvolvimento)

### Instalação Rápida

```bash
# 1. Clone o repositório
git clone https://github.com/kenissongmelo/keninDuty.git
cd keninDuty

# 2. Configure as variáveis de ambiente
cp docs/setup/env.example .env
# Edite o .env com suas credenciais

# 3. Execute o setup automatizado
chmod +x docs/setup/run.sh
./docs/setup/run.sh
```

### Configuração Manual

```bash
# Instalar dependências
go mod tidy

# Configurar credenciais do Google Cloud
export GOOGLE_APPLICATION_CREDENTIALS="service-account.json"

# Executar o projeto
go run main.go
```

Acesse: `http://localhost:8081/swagger/index.html`

## 📚 Documentação Completa

| Documento | Descrição |
|-----------|-----------|
| **[📋 Índice da Documentação](docs/README.md)** | Portal central de toda documentação |
| **[⚙️ Setup Completo](docs/setup/SETUP_COMPLETO.md)** | Configuração detalhada passo a passo |
| **[📡 API Documentation](docs/api/API_DOCUMENTATION.md)** | Referência completa da API |
| **[🔗 Guia de Integração](docs/integration/INTEGRATION_GUIDE.md)** | Como integrar com Backstage |
| **[🛡️ Configuração de Segurança](docs/security/SECURITY_SETUP.md)** | Guia de segurança para produção |

## 🔌 Integrações

### Providers de Monitoramento
- **New Relic** - Webhook para alertas
- **DataDog** - Integração via API
- **Grafana** - Webhooks personalizados

### Sistemas de Plantão
- **Backstage** - Plugin visual completo
- **API REST** - Integração customizada

### Comunicação
- **Twilio** - Chamadas telefônicas
- **Google Cloud TTS** - Conversão texto-fala
- **Google Cloud Storage** - Armazenamento de áudios

## 🌐 Endpoints Principais

```bash
# Health Check
GET /health

# Webhook para alertas
POST /webhook/newrelic
POST /webhook/datadog  
POST /webhook/grafana

# Gestão de times
GET /api/teams
POST /api/teams

# Gestão de alertas
GET /api/alerts
POST /api/alerts

# Sessões de chamadas
GET /api/sessions
POST /api/sessions
```

**📊 Swagger UI**: `http://localhost:8081/swagger/index.html`

## 🔧 Configuração

### Variáveis de Ambiente Essenciais

```bash
# Twilio
TWILIO_ACCOUNT_SID=ACxxxxxxxxxx
TWILIO_AUTH_TOKEN=xxxxxxxxxx
TWILIO_PHONE_NUMBER=+1234567890

# Google Cloud
GOOGLE_APPLICATION_CREDENTIALS=service-account.json
GOOGLE_CLOUD_PROJECT=your-project
GOOGLE_CLOUD_BUCKET=your-bucket

# Servidor
SERVER_PORT=8081
NGROK_URL=https://your-ngrok.ngrok.app
```

📄 **Exemplo completo**: [`docs/setup/env.example`](docs/setup/env.example)

## 🛡️ Segurança

⚠️ **IMPORTANTE**: Antes de publicar no GitHub, execute a auditoria de segurança:

```bash
# Verificar se não há credenciais expostas
git status --porcelain | grep -E "\.env|\.vscode|service-account"

# Se retornar arquivos, remova do Git antes do commit
```

📖 **Guia completo**: [`docs/security/SECURITY_SETUP.md`](docs/security/SECURITY_SETUP.md)

## 🤝 Frontend - Backstage Plugin

O **Watchful-Kenin-Portal** é o plugin para Backstage que oferece interface visual:

```bash
# Clone o plugin separadamente
git clone https://github.com/kenissongmelo/watchful-kenin-portal.git
```

🎛️ **Documentação**: [`docs/integration/PLUGIN_DOCUMENTATION.md`](docs/integration/PLUGIN_DOCUMENTATION.md)

## 📝 Logs e Monitoramento

```bash
# Logs em tempo real
tail -f logs/keninduty.log

# Métricas do sistema
curl http://localhost:8081/api/metrics

# Status das integrações
curl http://localhost:8081/api/health
```

## 🚨 Troubleshooting

### Problemas Comuns

1. **Erro de credenciais**: Verifique as variáveis de ambiente
2. **Falha nas chamadas**: Confirme configuração do Twilio
3. **TTS não funciona**: Valide service account do Google Cloud
4. **Webhook não recebe**: Confirme URL do ngrok

### Debug Mode

```bash
# Ativar logs detalhados
export DEBUG=true
go run main.go
```

## 📄 Licença

MIT License - veja o arquivo [LICENSE](LICENSE) para detalhes.

## 👨‍💻 Autor

**Kenissom Melo**
- GitHub: [@kenissongmelo](https://github.com/kenissongmelo)
- LinkedIn: [kenisson-melo](https://linkedin.com/in/kenisson-melo)

## 🤝 Contribuindo

1. Fork o projeto
2. Crie uma branch para sua feature (`git checkout -b feature/AmazingFeature`)
3. Commit suas mudanças (`git commit -m 'Add some AmazingFeature'`)
4. Push para a branch (`git push origin feature/AmazingFeature`)
5. Abra um Pull Request

## 📞 Suporte

- **Issues**: [GitHub Issues](https://github.com/kenissongmelo/keninDuty/issues)
- **Discussões**: [GitHub Discussions](https://github.com/kenissongmelo/keninDuty/discussions)
- **Email**: Para questões de segurança

---

⭐ **Se este projeto te ajudou, considere dar uma estrela!**