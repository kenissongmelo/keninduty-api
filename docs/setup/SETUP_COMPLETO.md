# 🚨 Sistema KeninDuty - Chamadas Automáticas de Plantão

![Version](https://img.shields.io/badge/version-1.0.0-blue.svg)
![Go](https://img.shields.io/badge/go-1.21+-00ADD8.svg)
![TypeScript](https://img.shields.io/badge/TypeScript-007ACC?logo=typescript&logoColor=white)
![React](https://img.shields.io/badge/React-20232A?logo=react&logoColor=61DAFB)
![Backstage](https://img.shields.io/badge/Backstage-9BF0E1?logo=backstage&logoColor=000)

Sistema completo para **chamadas automáticas de plantão** com interface visual moderna. Integra **Google Cloud TTS**, **Twilio**, **Backstage** e múltiplos providers de monitoramento.

## 🌟 Visão Geral

O **KeninDuty** é composto por dois projetos que trabalham juntos:

### 🔧 [KeninDuty API](https://github.com/kenissongmelo/keninDuty) (Backend)
- **Linguagem:** Go + Gin Framework
- **Função:** API REST para processar alertas e fazer chamadas
- **Porta:** 8081
- **Características:**
  - Recebe webhooks de New Relic, DataDog, Grafana
  - Converte texto em áudio (Google TTS)
  - Faz chamadas automáticas (Twilio)
  - Gerencia times e escalas de plantão

### 🎨 [Watchful-Kenin-Portal](https://github.com/kenissongmelo/watchful-kenin-portal) (Frontend)
- **Linguagem:** TypeScript + React
- **Função:** Plugin para Backstage com interface visual
- **Porta:** 3000 (integrado ao Backstage)
- **Características:**
  - Dashboard com estatísticas em tempo real
  - Gestão visual de times e escalas
  - Logs em tempo real
  - Configuração de providers

## 🏗️ Arquitetura

```mermaid
graph TB
    subgraph "Providers"
        NR[🔴 New Relic]
        DD[🐶 DataDog] 
        GF[📊 Grafana]
    end
    
    subgraph "KeninDuty Backend"
        API[🚀 Go API<br/>:8081]
        TTS[🎵 Google TTS]
        STORAGE[☁️ Google Storage]
    end
    
    subgraph "Frontend"
        BS[🎭 Backstage<br/>:3000]
        PLUGIN[🎛️ Kenin Portal Plugin]
    end
    
    subgraph "External"
        TWILIO[📞 Twilio]
        PHONE[📱 Telefones]
        NGROK[🌐 Ngrok]
    end
    
    NR --> API
    DD --> API
    GF --> API
    
    API --> TTS
    API --> STORAGE
    API --> TWILIO
    TWILIO --> NGROK
    NGROK --> API
    TWILIO --> PHONE
    
    BS --> PLUGIN
    PLUGIN --> API
    
    style API fill:#e1f5fe
    style PLUGIN fill:#f3e5f5
    style TWILIO fill:#fff3e0
```

## 🚀 Quick Start

### 1️⃣ Configurar Backend (KeninDuty API)

```bash
# Clonar repositório
git clone https://github.com/kenissongmelo/keninDuty.git
cd keninDuty

# Configurar credenciais
cp env.example .env
# Editar .env com suas credenciais Twilio e Google Cloud

# Configurar ngrok
ngrok http 8081
# Copiar URL e atualizar NGROK_URL no .env

# Executar
./run.sh
```

**✅ Verificar:** `http://localhost:8081/swagger`

### 2️⃣ Configurar Frontend (Plugin Backstage)

```bash
# No seu projeto Backstage
cd packages/
git clone https://github.com/kenissongmelo/watchful-kenin-portal.git
cd watchful-kenin-portal
npm install

# Voltar para raiz e configurar
cd ../../
# Editar packages/app/package.json
# Editar packages/app/src/App.tsx  
# Editar app-config.yaml

# Executar Backstage
yarn dev
```

**✅ Verificar:** `http://localhost:3000/kenin-duty`

### 3️⃣ Testar Integração

```bash
# Teste de chamada
curl -X POST http://localhost:8081/call \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "+5511999999999",
    "message": "Sistema KeninDuty funcionando!"
  }'
```

## 📋 Funcionalidades

### 🔔 Alertas Automáticos
- **New Relic:** Webhook para alertas de infraestrutura
- **DataDog:** Webhook para métricas e logs
- **Grafana:** Webhook para dashboards e alertas
- **Customizáveis:** Adicione outros providers facilmente

### 📞 Chamadas Inteligentes
- **TTS:** Converte alertas em áudio natural (Google Cloud TTS)
- **Twilio:** Faz chamadas para números reais
- **Retentativas:** Sistema automático de retry
- **Webhooks:** Acompanha status das chamadas em tempo real

### 👥 Gestão de Times
- **Times:** Crie e gerencie times de plantão
- **Membros:** Adicione membros com telefone, email, função
- **Escalas:** Configure rotações automáticas
- **On-Call:** Veja quem está de plantão agora

### 📊 Dashboard Completo
- **Estatísticas:** Métricas em tempo real
- **Logs:** Acompanhe todas as atividades
- **Interface Visual:** Moderna e intuitiva
- **Backstage:** Integração nativa com seu portal developer

## 📖 Documentação

### 📡 Backend API
- **[API_DOCUMENTATION.md](API_DOCUMENTATION.md)** - Documentação completa da API
- **Swagger UI:** `http://localhost:8081/swagger`
- **Endpoints:** Chamadas, teams, schedules, webhooks, logs

### 🎛️ Frontend Plugin
- **[PLUGIN_DOCUMENTATION.md](PLUGIN_DOCUMENTATION.md)** - Documentação do plugin
- **Interface:** Dashboard, gestão de times, logs em tempo real
- **Componentes:** React + Material-UI + TypeScript

### 🔗 Integração
- **[INTEGRATION_GUIDE.md](INTEGRATION_GUIDE.md)** - Guia de integração completa
- **Setup:** Passo a passo para configurar tudo
- **Troubleshooting:** Solução de problemas comuns

## ⚙️ Configuração

### Variáveis de Ambiente (Backend)

```bash
# Twilio (obrigatório)
TWILIO_ACCOUNT_SID=AC1234567890abcdef
TWILIO_AUTH_TOKEN=your_auth_token
TWILIO_PHONE_NUMBER=+14155551234

# Google Cloud (obrigatório)
GOOGLE_CLOUD_PROJECT=your-project
GOOGLE_CLOUD_BUCKET=your-bucket
GOOGLE_APPLICATION_CREDENTIALS=service-account.json

# Ngrok (obrigatório para webhooks)
NGROK_URL=https://abc123.ngrok.io

# Servidor
SERVER_PORT=8081
```

### Configuração Backstage (Frontend)

```yaml
# app-config.yaml
keninduty:
  baseUrl: 'http://localhost:8081'
  refreshInterval: 5000

integrations:
  newrelic:
    - apiKey: ${NEWRELIC_API_KEY}
  datadog:
    - apiKey: ${DATADOG_API_KEY}
  grafana:
    - url: ${GRAFANA_URL}
      token: ${GRAFANA_TOKEN}
```

## 🧪 Exemplos de Uso

### Criar Time via Plugin

1. Acessar `http://localhost:3000/kenin-duty`
2. Ir para aba "Times"
3. Clicar em "Novo Time"
4. Preencher dados dos membros

### Configurar Webhook New Relic

```bash
# URL no New Relic
https://sua-url-ngrok.ngrok.io/webhook/newrelic

# Exemplo de payload que será enviado
{
  "account_id": 12345,
  "condition_name": "High CPU Usage",
  "current_state": "open",
  "details": "CPU usage is above 90%",
  "severity": "critical"
}
```

### Simular Alerta

```bash
curl -X POST http://localhost:8081/webhook/newrelic \
  -H "Content-Type: application/json" \
  -d '{
    "condition_name": "Teste de Alerta",
    "current_state": "open", 
    "details": "Sistema testando chamada automática",
    "severity": "critical"
  }'
```

## 🔧 Desenvolvimento

### Estrutura dos Projetos

```
KeninDuty (Backend)/
├── main.go              # API principal
├── handlers/            # Handlers HTTP
├── services/            # Lógica de negócio
├── providers/           # Integrações (Twilio, Google)
├── models/              # Estruturas de dados
└── docs/                # Swagger docs

Watchful-Kenin-Portal (Frontend)/
├── src/
│   ├── components/      # Componentes React
│   ├── services/        # Integração com API
│   ├── hooks/           # Custom hooks
│   └── types/           # TypeScript types
└── package.json
```

### Scripts de Desenvolvimento

```bash
# Backend
./run.sh                 # Executar backend
go test ./...            # Testes
go build                 # Build

# Frontend  
npm run dev              # Desenvolvimento
npm test                 # Testes
npm run build            # Build produção
```

## 📊 Métricas e Monitoramento

### Dashboard do Plugin

- **Chamadas Hoje:** Total de chamadas realizadas
- **Taxa de Sucesso:** % de chamadas bem-sucedidas  
- **Sessões Ativas:** Chamadas em andamento
- **Tempo Médio:** Duração média das chamadas

### Logs em Tempo Real

- **Filtros:** Por nível, categoria, período
- **Auto-refresh:** Atualização automática
- **Busca:** Pesquisa em tempo real nos logs

### API Metrics

```bash
# Estatísticas gerais
GET /stats

# Detalhes de sessão
GET /session/{sessionId}

# Logs em tempo real
GET /logs/realtime
```

## 🚨 Troubleshooting

### Problemas Comuns

#### ❌ Erro 21205 (Twilio)
**Causa:** NGROK_URL não configurado
**Solução:** 
```bash
ngrok http 8081
export NGROK_URL=https://abc123.ngrok.io
```

#### ❌ Plugin não carrega
**Causa:** API não acessível
**Solução:**
```bash
curl http://localhost:8081/stats
# Verificar CORS e connectivity
```

#### ❌ Webhooks não funcionam
**Causa:** URL não pública
**Solução:**
1. Verificar ngrok: `http://localhost:4040`
2. Testar manualmente com curl
3. Verificar logs da API

## 🔐 Segurança

- ✅ **CORS configurado** para localhost:3000
- ✅ **Validação de entrada** em todos os endpoints
- ✅ **Logs mascarados** para dados sensíveis
- ✅ **HTTPS recomendado** para produção

## 🚀 Deploy

### Docker Compose

```yaml
version: '3.8'
services:
  keninduty-api:
    build: ./keninDuty
    ports:
      - "8081:8081"
    environment:
      - TWILIO_ACCOUNT_SID=${TWILIO_ACCOUNT_SID}
      - NGROK_URL=${NGROK_URL}

  backstage:
    build: ./backstage-app
    ports:
      - "3000:3000"
    depends_on:
      - keninduty-api
```

### Produção

1. **Backend:** Deploy em cloud com HTTPS
2. **Frontend:** Build estático integrado ao Backstage
3. **Database:** Migrar de memory para PostgreSQL/MySQL
4. **Monitoring:** Adicionar APM e alertas

## 🤝 Contribuição

### Como Contribuir

1. **Fork** ambos os repositórios
2. **Clone** seus forks
3. **Desenvolva** suas features
4. **Teste** a integração completa
5. **Abra** Pull Requests

### Roadmap

- [ ] **Mobile App:** App para receber notificações
- [ ] **Mais Providers:** PagerDuty, Slack, Teams
- [ ] **AI Integration:** Classificação inteligente de alertas
- [ ] **Multi-tenant:** Suporte a múltiplas organizações
- [ ] **Analytics:** Dashboard avançado de métricas

## 📄 Licença

Ambos os projetos estão sob licença **MIT**.

## 🆘 Suporte

- **GitHub Issues:**
  - [KeninDuty Backend](https://github.com/kenissongmelo/keninDuty/issues)
  - [Watchful Portal Plugin](https://github.com/kenissongmelo/watchful-kenin-portal/issues)
- **Email:** kenissonmelo@email.com
- **Discord:** [Backstage Community](https://discord.gg/backstage)

---

## 🎯 Casos de Uso

### 🏢 Empresas de Tecnologia
- **DevOps Teams:** Alertas de infraestrutura
- **SRE Teams:** Incident response automático
- **Development Teams:** Alertas de aplicação

### 🏥 Ambientes Críticos
- **Healthcare:** Sistemas de monitoramento médico
- **Finance:** Alertas de transações e fraude
- **E-commerce:** Alertas de vendas e performance

### 🔧 Casos Específicos
- **Black Friday:** Escalação automática em picos
- **Manutenção:** Notificações de sistemas offline
- **Deployment:** Alertas de falhas em releases

---

**🌟 Sistema completo funcionando: Do alerta à chamada em segundos!**

**⭐ Se este projeto te ajudou, considere dar estrelas nos repositórios:**
- [⭐ KeninDuty Backend](https://github.com/kenissongmelo/keninDuty)
- [⭐ Watchful-Kenin-Portal Plugin](https://github.com/kenissongmelo/watchful-kenin-portal)