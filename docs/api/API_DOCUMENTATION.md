# 📡 KeninDuty API Documentation

![Version](https://img.shields.io/badge/version-1.0.0-blue.svg)
![Go](https://img.shields.io/badge/go-1.21+-00ADD8.svg)
![License](https://img.shields.io/badge/license-MIT-green.svg)

**KeninDuty** é uma API robusta para **chamadas automáticas de plantão** que integra **Google Cloud TTS**, **Twilio** e **múltiplos providers de monitoramento** (New Relic, DataDog, Grafana).

## 🌟 Características

- ✅ **Chamadas automáticas** via Twilio com TTS
- ✅ **Webhooks** para New Relic, DataDog e Grafana  
- ✅ **Gestão de times** e escalas de plantão
- ✅ **Sessões e retentativas** automáticas
- ✅ **Swagger UI** para documentação interativa
- ✅ **CORS** habilitado para integração frontend

## 🚀 Quick Start

### Instalação

```bash
# Clonar repositório
git clone https://github.com/kenissongmelo/keninDuty.git
cd keninDuty

# Configurar variáveis de ambiente
cp env.example .env
# Editar .env com suas credenciais

# Executar
./run.sh
```

### URL Base
```
http://localhost:8081
```

### Swagger UI
```
http://localhost:8081/swagger/index.html
```

## 📋 Endpoints da API

### 🔗 Índice de Endpoints

| Categoria | Método | Endpoint | Descrição |
|-----------|--------|----------|-----------|
| **Chamadas** | `POST` | `/call` | Fazer chamada automática |
| | `GET/POST` | `/twiml` | Endpoint TwiML para Twilio |
| | `POST` | `/status` | Webhook de status da Twilio |
| **Sessões** | `GET` | `/stats` | Estatísticas das sessões |
| | `GET` | `/session/{id}` | Detalhes de uma sessão |
| **Teams** | `GET` | `/teams` | Listar times |
| | `POST` | `/teams` | Criar time |
| | `GET` | `/teams/{id}` | Obter time |
| | `PUT` | `/teams/{id}` | Atualizar time |
| | `DELETE` | `/teams/{id}` | Deletar time |
| **Schedules** | `GET` | `/schedules` | Listar escalas |
| | `POST` | `/schedules` | Criar escala |
| | `GET` | `/schedules/{id}` | Obter escala |
| | `PUT` | `/schedules/{id}` | Atualizar escala |
| | `DELETE` | `/schedules/{id}` | Deletar escala |
| **OnCall** | `GET` | `/oncall/current` | Quem está de plantão |
| | `GET` | `/oncall/alerts/{alertId}` | OnCall para um alerta |
| | `POST` | `/oncall/alerts/{alertId}` | Atribuir OnCall para alerta |
| **Webhooks** | `POST` | `/webhook/newrelic` | Webhook New Relic |
| | `POST` | `/webhook/datadog` | Webhook DataDog |
| | `POST` | `/webhook/grafana` | Webhook Grafana |
| | `POST` | `/test-webhook` | Teste de webhook |

---

## 📞 Chamadas

### POST `/call`
Realiza uma chamada automática com TTS.

**Request:**
```json
{
  "phone": "+5511999999999",
  "message": "Alerta crítico no sistema de produção"
}
```

**Response:**
```json
{
  "callSid": "CA1234567890abcdef",
  "audioURL": "https://storage.googleapis.com/bucket/audio_123.mp3",
  "success": true,
  "message": "Chamada iniciada com sucesso",
  "sessionID": "session_123456789",
  "retryCount": 0
}
```

**cURL:**
```bash
curl -X POST http://localhost:8081/call \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "+5511999999999",
    "message": "Teste de chamada automática"
  }'
```

### GET/POST `/twiml`
Endpoint TwiML para o Twilio reproduzir áudio.

**Query Parameters:**
- `audio_url` (required): URL do áudio no Google Cloud Storage

**Response (XML):**
```xml
<?xml version="1.0" encoding="UTF-8"?>
<Response>
    <Play>https://storage.googleapis.com/bucket/audio_123.mp3</Play>
    <Hangup/>
</Response>
```

### POST `/status`
Webhook para receber notificações de status da Twilio.

**Form Data:**
- `CallStatus`: Status da chamada (initiated, ringing, answered, etc.)
- `CallSid`: SID da chamada
- `CallDuration`: Duração da chamada

**Query Parameters:**
- `session_id`: ID da sessão (opcional)
- `audio_url`: URL do áudio (opcional)
- `alert_id`: ID do alerta (opcional)

---

## 📊 Sessões e Estatísticas

### GET `/stats`
Retorna estatísticas agregadas das sessões.

**Response:**
```json
{
  "totalSessions": 25,
  "activeSessions": 3,
  "completedSessions": 20,
  "failedSessions": 2,
  "averageCallDuration": 45.5,
  "totalCallsToday": 12,
  "successRate": 88.0
}
```

### GET `/session/{id}`
Retorna detalhes de uma sessão específica.

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "session_123456789",
    "phone": "+5511999999999",
    "message": "Alerta crítico",
    "audioURL": "https://storage.googleapis.com/bucket/audio_123.mp3",
    "callSids": ["CA1234567890abcdef"],
    "status": "completed",
    "retryCount": 1,
    "createdAt": "2025-01-08T10:30:00Z",
    "updatedAt": "2025-01-08T10:32:15Z"
  }
}
```

---

## 👥 Teams

### GET `/teams`
Lista todos os times.

**Response:**
```json
{
  "success": true,
  "data": [
    {
      "id": "team_123",
      "name": "DevOps Team",
      "description": "Time responsável pela infraestrutura",
      "members": [
        {
          "id": "member_1",
          "name": "João Silva",
          "phone": "+5511999999999",
          "email": "joao@empresa.com",
          "role": "primary"
        }
      ],
      "createdAt": "2025-01-01T00:00:00Z",
      "updatedAt": "2025-01-08T10:00:00Z"
    }
  ]
}
```

### POST `/teams`
Cria um novo time.

**Request:**
```json
{
  "name": "DevOps Team",
  "description": "Time responsável pela infraestrutura",
  "members": [
    {
      "name": "João Silva",
      "phone": "+5511999999999",
      "email": "joao@empresa.com",
      "role": "primary"
    },
    {
      "name": "Maria Santos",
      "phone": "+5511888888888",
      "email": "maria@empresa.com",
      "role": "secondary"
    }
  ]
}
```

### GET `/teams/{id}`
Obtém detalhes de um time específico.

### PUT `/teams/{id}`
Atualiza um time existente.

### DELETE `/teams/{id}`
Remove um time.

---

## 📅 Schedules

### GET `/schedules`
Lista escalas de plantão.

**Query Parameters:**
- `teamId` (opcional): Filtrar por time

**Response:**
```json
{
  "success": true,
  "data": [
    {
      "id": "schedule_123",
      "teamId": "team_123",
      "name": "Plantão DevOps - Janeiro",
      "startDate": "2025-01-01T00:00:00Z",
      "endDate": "2025-01-31T23:59:59Z",
      "rotationHours": 168,
      "members": [
        {
          "memberId": "member_1",
          "startTime": "2025-01-01T00:00:00Z",
          "endTime": "2025-01-08T00:00:00Z"
        }
      ]
    }
  ]
}
```

### POST `/schedules`
Cria uma nova escala.

### GET `/schedules/{id}`
Obtém detalhes de uma escala.

### PUT `/schedules/{id}`
Atualiza uma escala.

### DELETE `/schedules/{id}`
Remove uma escala.

---

## 🚨 OnCall

### GET `/oncall/current`
Retorna quem está de plantão no momento.

**Query Parameters:**
- `teamId` (opcional): Filtrar por time
- `alertId` (opcional): Para um alerta específico

**Response:**
```json
{
  "success": true,
  "data": [
    {
      "memberId": "member_1",
      "name": "João Silva",
      "phone": "+5511999999999",
      "email": "joao@empresa.com",
      "role": "primary",
      "onCallStart": "2025-01-08T00:00:00Z",
      "onCallEnd": "2025-01-15T00:00:00Z"
    }
  ]
}
```

### GET `/oncall/alerts/{alertId}`
Retorna informações de plantão para um alerta específico.

### POST `/oncall/alerts/{alertId}`
Atribui responsável de plantão para um alerta.

---

## 🔔 Webhooks dos Providers

### POST `/webhook/newrelic`
Recebe alertas do New Relic.

**Request Body (New Relic):**
```json
{
  "account_id": 12345,
  "account_name": "Empresa",
  "condition_id": 67890,
  "condition_name": "High CPU Usage",
  "current_state": "open",
  "details": "CPU usage is above 90%",
  "event_type": "INCIDENT_OPEN",
  "incident_id": 11111,
  "incident_url": "https://alerts.newrelic.com/incidents/11111",
  "policy_name": "Infrastructure Alerts",
  "severity": "critical",
  "timestamp": 1641635200
}
```

### POST `/webhook/datadog`
Recebe alertas do DataDog.

**Request Body (DataDog):**
```json
{
  "title": "High Memory Usage",
  "text": "Memory usage is above 85%",
  "status": "alert",
  "severity": "error",
  "date_created": 1641635200,
  "org": {
    "id": 123,
    "name": "Empresa"
  },
  "tags": ["env:production", "service:api"]
}
```

### POST `/webhook/grafana`
Recebe alertas do Grafana.

**Request Body (Grafana):**
```json
{
  "title": "API Response Time Alert",
  "message": "API response time is above threshold",
  "state": "alerting",
  "ruleId": 1,
  "ruleName": "API Performance",
  "evalMatches": [
    {
      "value": 1500,
      "metric": "response_time_ms",
      "tags": {"service": "api"}
    }
  ],
  "orgId": 1,
  "time": 1641635200
}
```

---

## 🔧 Configuração

### Variáveis de Ambiente

```bash
# Servidor
SERVER_PORT=8081

# Twilio
TWILIO_ACCOUNT_SID=AC1234567890abcdef
TWILIO_AUTH_TOKEN=your_auth_token
TWILIO_PHONE_NUMBER=+14155551234

# Google Cloud
GOOGLE_CLOUD_PROJECT=your-project
GOOGLE_CLOUD_BUCKET=your-bucket
GOOGLE_APPLICATION_CREDENTIALS=service-account.json

# Ngrok (para webhooks)
NGROK_URL=https://abc123.ngrok.io

# Database
KENINDUTY_DATABASE_TYPE=memory

# Retry
MAX_RETRIES=3
RETRY_DELAY_SECONDS=30
```

### Configuração do Ngrok

```bash
# Instalar ngrok
brew install ngrok

# Executar ngrok
ngrok http 8081

# Copiar URL e configurar
export NGROK_URL=https://abc123.ngrok.io
```

---

## 📖 Exemplos de Uso

### Fluxo Completo: Alerta → Chamada

1. **Criar Time:**
```bash
curl -X POST http://localhost:8081/teams \
  -H "Content-Type: application/json" \
  -d '{
    "name": "DevOps Team",
    "members": [
      {
        "name": "João Silva",
        "phone": "+5511999999999",
        "email": "joao@empresa.com",
        "role": "primary"
      }
    ]
  }'
```

2. **Criar Escala:**
```bash
curl -X POST http://localhost:8081/schedules \
  -H "Content-Type: application/json" \
  -d '{
    "teamId": "team_123",
    "name": "Plantão Janeiro",
    "startDate": "2025-01-01T00:00:00Z",
    "endDate": "2025-01-31T23:59:59Z",
    "members": [
      {
        "memberId": "member_1",
        "startTime": "2025-01-08T00:00:00Z",
        "endTime": "2025-01-15T00:00:00Z"
      }
    ]
  }'
```

3. **Simular Alerta (New Relic):**
```bash
curl -X POST http://localhost:8081/webhook/newrelic \
  -H "Content-Type: application/json" \
  -d '{
    "account_id": 12345,
    "condition_name": "High CPU Usage",
    "current_state": "open",
    "details": "CPU usage is above 90%",
    "severity": "critical",
    "timestamp": 1641635200
  }'
```

4. **Verificar Estatísticas:**
```bash
curl http://localhost:8081/stats
```

---

## 🚨 Troubleshooting

### Problemas Comuns

#### ❌ Erro 21205 (Twilio URL inválida)
**Causa:** NGROK_URL não configurado ou inválido
**Solução:**
```bash
# Verificar ngrok
ngrok http 8081

# Configurar URL
export NGROK_URL=https://abc123.ngrok.io
```

#### ❌ Erro de TTS/Storage
**Causa:** Credenciais Google Cloud inválidas
**Solução:**
```bash
# Verificar arquivo de credenciais
ls -la service-account.json

# Testar autenticação
gcloud auth list
```

#### ❌ Webhook não recebido
**Causa:** URL não acessível externamente
**Solução:**
1. Verificar se ngrok está rodando
2. Verificar CORS habilitado
3. Verificar logs da aplicação

---

## 📊 Códigos de Status

| Código | Descrição |
|--------|-----------|
| `200` | Sucesso |
| `201` | Criado com sucesso |
| `400` | Requisição inválida |
| `404` | Recurso não encontrado |
| `500` | Erro interno do servidor |

---

## 🔐 Segurança

- ✅ **CORS** configurado para todas as origens
- ✅ **Validação** de entrada em todos os endpoints
- ✅ **Mascaramento** de dados sensíveis nos logs
- ✅ **HTTPS** recomendado para produção (via ngrok/proxy)

---

## 📝 Logs

### Estrutura dos Logs

```
🚀 Iniciando processo de chamada com TTS e retentativas
📱 Telefone: +5511999999999
💬 Mensagem: Alerta crítico no sistema
🎵 Gerando áudio...
📤 Fazendo upload do áudio...
📞 Iniciando primeira chamada...
✅ Processo iniciado com sucesso! Sessão: session_123456789
```

### Monitoramento

```bash
# Logs em tempo real
tail -f logs/keninduty.log

# Verificar estatísticas
curl http://localhost:8081/stats

# Verificar sessão específica
curl http://localhost:8081/session/session_123456789
```

---

## 🤝 Contribuição

1. Fork o projeto
2. Crie uma branch (`git checkout -b feature/nova-feature`)
3. Commit suas mudanças (`git commit -am 'Add nova feature'`)
4. Push para a branch (`git push origin feature/nova-feature`)
5. Abra um Pull Request

---

## 📄 Licença

Este projeto está sob a licença MIT. Veja o arquivo [LICENSE](LICENSE) para detalhes.

---

## 🆘 Suporte

- **GitHub Issues**: [github.com/kenissongmelo/keninDuty/issues](https://github.com/kenissongmelo/keninDuty/issues)
- **Email**: kenissonmelo@email.com
- **Documentação**: Este README e Swagger UI

---

**🌟 Se este projeto te ajudou, considere dar uma estrela no GitHub!**