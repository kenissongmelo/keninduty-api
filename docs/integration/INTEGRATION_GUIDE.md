# 🔗 Guia de Integração: KeninDuty + Watchful-Kenin-Portal

Este guia mostra como configurar e integrar o **KeninDuty** (backend API) com o **Watchful-Kenin-Portal** (plugin Backstage) para criar um sistema completo de chamadas de plantão.

## 🏗️ Arquitetura da Solução

```mermaid
graph TB
    subgraph "Providers de Monitoramento"
        NR[New Relic]
        DD[DataDog] 
        GF[Grafana]
    end
    
    subgraph "KeninDuty Backend (Go)"
        API[REST API :8081]
        TTS[Google TTS]
        STORAGE[Google Storage]
        TWILIO[Twilio]
    end
    
    subgraph "Backstage Frontend"
        PLUGIN[Watchful-Kenin-Portal Plugin]
        UI[Interface Web :3000]
    end
    
    subgraph "External Services"
        NGROK[Ngrok Tunnel]
        PHONE[📞 Telefones]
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
    
    UI --> PLUGIN
    PLUGIN --> API
```

## 📋 Checklist de Setup Completo

### ✅ 1. KeninDuty Backend

- [ ] Credenciais do Twilio configuradas
- [ ] Service Account do Google Cloud configurado
- [ ] Ngrok instalado e configurado
- [ ] Variáveis de ambiente definidas
- [ ] API rodando em `localhost:8081`
- [ ] Swagger acessível em `localhost:8081/swagger`

### ✅ 2. Backstage + Plugin

- [ ] Backstage app configurado
- [ ] Plugin clonado em `packages/`
- [ ] Dependências instaladas
- [ ] Rotas registradas no App.tsx
- [ ] app-config.yaml configurado
- [ ] Plugin acessível em `localhost:3000/kenin-duty`

### ✅ 3. Integração

- [ ] Plugin consegue acessar API
- [ ] Dados são exibidos no dashboard
- [ ] Logs em tempo real funcionando
- [ ] Formulários de times funcionando
- [ ] Webhooks configurados nos providers

## 🚀 Setup Passo a Passo

### Passo 1: Configurar KeninDuty Backend

```bash
# 1. Clonar repositório backend
git clone https://github.com/kenissongmelo/keninDuty.git
cd keninDuty

# 2. Configurar credenciais
cp env.example .env
# Editar .env com suas credenciais

# 3. Configurar ngrok
ngrok http 8081
# Copiar URL e atualizar NGROK_URL no .env

# 4. Executar
./run.sh
```

**Verificar se backend está funcionando:**
```bash
curl http://localhost:8081/stats
```

### Passo 2: Configurar Plugin Backstage

```bash
# 1. No diretório do Backstage
cd your-backstage-app/packages/

# 2. Clonar plugin
git clone https://github.com/kenissongmelo/watchful-kenin-portal.git
cd watchful-kenin-portal

# 3. Instalar dependências
npm install

# 4. Voltar para raiz do Backstage
cd ../../

# 5. Registrar plugin
# Editar packages/app/package.json
# Editar packages/app/src/App.tsx
# Editar app-config.yaml

# 6. Executar Backstage
yarn dev
```

**Verificar se plugin está funcionando:**
- Acessar `http://localhost:3000/kenin-duty`
- Verificar se dados do dashboard carregam
- Verificar se não há erros no console

### Passo 3: Configurar Providers

#### New Relic
```bash
# Configurar webhook no New Relic para:
# URL: https://sua-url-ngrok.ngrok.io/webhook/newrelic
# Method: POST
# Content-Type: application/json
```

#### DataDog  
```bash
# Configurar webhook no DataDog para:
# URL: https://sua-url-ngrok.ngrok.io/webhook/datadog
# Method: POST
```

#### Grafana
```bash
# Configurar notification channel para:
# URL: https://sua-url-ngrok.ngrok.io/webhook/grafana
# Type: webhook
```

## 🔄 Fluxo de Funcionamento

### 1. Alerta Recebido
```
Provider → Webhook → KeninDuty API → Processa Alerta
```

### 2. Buscar Quem Está de Plantão
```
KeninDuty → Consulta Database → Retorna Membro Responsável
```

### 3. Gerar e Fazer Chamada
```
KeninDuty → Google TTS → Google Storage → Twilio → Telefone
```

### 4. Acompanhar Status
```
Twilio → Webhook Status → KeninDuty → Plugin Backstage → Interface
```

### 5. Logs em Tempo Real
```
Plugin → Polling/WebSocket → KeninDuty API → Logs Atualizados
```

## 📊 Endpoints de Integração

### Backend → Plugin

O plugin consome estes endpoints da API:

```typescript
// Dashboard
GET /stats                    // Estatísticas gerais
GET /session/{id}            // Detalhes de sessão

// Teams
GET /teams                   // Listar times
POST /teams                  // Criar time
PUT /teams/{id}              // Atualizar time
DELETE /teams/{id}           // Deletar time

// Schedules  
GET /schedules               // Listar escalas
POST /schedules              // Criar escala
PUT /schedules/{id}          // Atualizar escala
DELETE /schedules/{id}       // Deletar escala

// OnCall
GET /oncall/current          // Quem está de plantão
GET /oncall/alerts/{alertId} // OnCall para alerta

// Logs
GET /logs/realtime           // Logs em tempo real

// Calls
POST /call                   // Fazer chamada manual
```

### Providers → Backend

Os providers enviam dados para estes webhooks:

```bash
POST /webhook/newrelic       # New Relic alerts
POST /webhook/datadog        # DataDog alerts  
POST /webhook/grafana        # Grafana alerts
```

## ⚙️ Configurações Importantes

### app-config.yaml (Backstage)

```yaml
keninduty:
  # URL da API KeninDuty
  baseUrl: 'http://localhost:8081'
  
  # Intervalo de refresh dos dados (ms)
  refreshInterval: 5000
  
  # Timeout para requests (ms)
  timeout: 10000

# Configurações dos providers (opcional)
integrations:
  newrelic:
    - apiKey: ${NEWRELIC_API_KEY}
      accountId: ${NEWRELIC_ACCOUNT_ID}
  
  datadog:
    - apiKey: ${DATADOG_API_KEY}
      appKey: ${DATADOG_APP_KEY}
  
  grafana:
    - url: ${GRAFANA_URL}
      token: ${GRAFANA_TOKEN}
```

### .env (KeninDuty)

```bash
# Servidor
SERVER_PORT=8081

# Twilio (OBRIGATÓRIO)
TWILIO_ACCOUNT_SID=AC1234567890abcdef
TWILIO_AUTH_TOKEN=your_auth_token
TWILIO_PHONE_NUMBER=+14155551234

# Google Cloud (OBRIGATÓRIO)
GOOGLE_CLOUD_PROJECT=your-project
GOOGLE_CLOUD_BUCKET=your-bucket
GOOGLE_APPLICATION_CREDENTIALS=service-account.json

# Ngrok (OBRIGATÓRIO para webhooks)
NGROK_URL=https://abc123.ngrok.io

# Database
KENINDUTY_DATABASE_TYPE=memory

# Retry
MAX_RETRIES=3
RETRY_DELAY_SECONDS=30

# Backstage Integration
BACKSTAGE_BASE_URL=http://localhost:3000
CALLBACK_URL=http://localhost:3000/api/keninduty/callback/call-status
```

## 🧪 Testando a Integração

### 1. Teste de Conectividade

```bash
# Testar se plugin consegue acessar API
curl http://localhost:8081/stats

# Verificar CORS
curl -H "Origin: http://localhost:3000" \
     -H "Access-Control-Request-Method: GET" \
     -X OPTIONS \
     http://localhost:8081/stats
```

### 2. Teste de Chamada Manual

**Via API direta:**
```bash
curl -X POST http://localhost:8081/call \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "+5511999999999",
    "message": "Teste de integração KeninDuty + Backstage"
  }'
```

**Via Plugin:**
1. Acessar `http://localhost:3000/kenin-duty`
2. Ir para aba "Chamadas"
3. Preencher formulário de teste
4. Verificar logs em tempo real

### 3. Teste de Webhook

```bash
# Simular webhook New Relic
curl -X POST http://localhost:8081/webhook/newrelic \
  -H "Content-Type: application/json" \
  -d '{
    "account_id": 12345,
    "condition_name": "Teste de Integração",
    "current_state": "open",
    "details": "Teste de webhook via integração",
    "severity": "critical"
  }'
```

### 4. Teste de Logs

1. Acessar plugin no Backstage
2. Ir para aba "Logs"
3. Fazer uma chamada de teste
4. Verificar se logs aparecem em tempo real

## 🔧 Troubleshooting

### Plugin não carrega dados

**Problema:** Dashboard vazio, dados não carregam
**Solução:**
1. Verificar se API está rodando: `curl http://localhost:8081/stats`
2. Verificar CORS no navegador (F12 → Console)
3. Verificar configuração `baseUrl` no app-config.yaml

### Webhooks não funcionam

**Problema:** Providers não conseguem enviar alertas
**Solução:**
1. Verificar se ngrok está rodando: `http://localhost:4040`
2. Verificar se NGROK_URL está configurado
3. Testar webhook manualmente com curl

### Logs não atualizam

**Problema:** Logs em tempo real não funcionam
**Solução:**
1. Verificar se refresh está habilitado no plugin
2. Verificar endpoint de logs: `curl http://localhost:8081/logs/realtime`
3. Verificar intervalo de refresh no app-config.yaml

### Erro de CORS

**Problema:** Browser bloqueia requests
**Solução:**
1. Verificar se CORS está habilitado na API
2. Adicionar localhost:3000 nas origens permitidas
3. Reiniciar backend após mudanças

## 📈 Monitoramento da Integração

### Métricas Importantes

- **Taxa de Sucesso:** % de chamadas bem-sucedidas
- **Tempo de Resposta:** Tempo entre alerta e chamada
- **Disponibilidade:** Uptime dos sistemas
- **Logs de Erro:** Falhas de integração

### Dashboards Recomendados

1. **Dashboard Operacional:**
   - Status dos sistemas (API, Plugin, Ngrok)
   - Métricas de chamadas em tempo real
   - Alertas ativos

2. **Dashboard de Performance:**
   - Tempo de resposta da API
   - Taxa de erro dos webhooks
   - Utilização de recursos

3. **Dashboard de Negócio:**
   - Estatísticas de plantão
   - Efetividade das chamadas
   - Relatórios por time

## 🚀 Deploy em Produção

### Considerações

1. **Segurança:**
   - HTTPS obrigatório
   - Credenciais em secrets manager
   - Autenticação nos endpoints

2. **Escalabilidade:**
   - Load balancer para múltiplas instâncias
   - Database persistente (não memory)
   - Monitoring e alertas

3. **Backup:**
   - Backup das configurações de teams
   - Backup dos logs históricos
   - Disaster recovery plan

### Exemplo Docker Compose

```yaml
version: '3.8'
services:
  keninduty-api:
    build: ./keninDuty
    ports:
      - "8081:8081"
    environment:
      - TWILIO_ACCOUNT_SID=${TWILIO_ACCOUNT_SID}
      - TWILIO_AUTH_TOKEN=${TWILIO_AUTH_TOKEN}
      - NGROK_URL=${NGROK_URL}
    volumes:
      - ./service-account.json:/app/service-account.json

  backstage:
    build: ./backstage-app  
    ports:
      - "3000:3000"
    depends_on:
      - keninduty-api
    environment:
      - KENINDUTY_API_URL=http://keninduty-api:8081
```

---

## 🎉 Próximos Passos

Após a integração completa, você pode:

1. **Configurar Times:** Adicionar seus times reais via plugin
2. **Configurar Providers:** Conectar New Relic, DataDog, Grafana
3. **Testar Fluxo Completo:** Simular alertas reais
4. **Personalizar Interface:** Adaptar plugin às suas necessidades
5. **Monitorar Sistema:** Acompanhar métricas e performance

**🌟 Sistema completo funcionando: Alertas automáticos + Interface visual + Chamadas de plantão!**