# 🎛️ Watchful-Kenin-Portal - Backstage Plugin Documentation

![Version](https://img.shields.io/badge/version-1.0.0-blue.svg)
![TypeScript](https://img.shields.io/badge/TypeScript-007ACC?logo=typescript&logoColor=white)
![React](https://img.shields.io/badge/React-20232A?logo=react&logoColor=61DAFB)
![Backstage](https://img.shields.io/badge/Backstage-9BF0E1?logo=backstage&logoColor=000)

**Watchful-Kenin-Portal** é um plugin para **Backstage** que fornece uma interface visual completa para gerenciar o sistema **KeninDuty**. Ele oferece dashboards, gestão de times, logs em tempo real e configuração de alertas.

## 🌟 Características

- 📊 **Dashboard Completo** - Visão geral do sistema e estatísticas
- 👥 **Gestão de Times** - Criar, editar e gerenciar times de plantão
- 📅 **Escalas de Plantão** - Configurar rotações e horários
- 🔔 **Gestão de Alertas** - Configurar e monitorar alertas
- 📋 **Logs em Tempo Real** - Acompanhar chamadas e eventos
- ⚙️ **Configurações** - Integrar com providers (New Relic, DataDog, Grafana)
- 🎨 **Design System** - Interface moderna e responsiva

## 🏗️ Arquitetura

### Integração com KeninDuty API

```mermaid
graph TB
    A[Backstage Frontend] --> B[Watchful-Kenin-Portal Plugin]
    B --> C[KeninDuty API Backend]
    C --> D[Twilio]
    C --> E[Google Cloud TTS]
    C --> F[Google Cloud Storage]
    
    G[New Relic] --> C
    H[DataDog] --> C
    I[Grafana] --> C
```

### Fluxo de Dados

1. **Frontend (Plugin)** → Interface do usuário no Backstage
2. **API Calls** → Comunicação com KeninDuty API (localhost:8081)
3. **Backend Processing** → KeninDuty processa alertas e chamadas
4. **Real-time Updates** → Plugin recebe atualizações via WebSocket/Polling

---

## 🚀 Instalação

### Pré-requisitos

- **Node.js** 18+
- **Backstage** app configurado
- **KeninDuty API** rodando (localhost:8081)

### Passo 1: Clonar o Plugin

```bash
# No diretório do seu Backstage app
cd packages/

# Clonar o plugin
git clone https://github.com/kenissongmelo/watchful-kenin-portal.git
cd watchful-kenin-portal

# Instalar dependências
npm install
```

### Passo 2: Configurar no Backstage

**Editar `packages/app/package.json`:**
```json
{
  "dependencies": {
    "@backstage/plugin-watchful-kenin-portal": "file:../watchful-kenin-portal"
  }
}
```

**Editar `packages/app/src/App.tsx`:**
```tsx
import { KeninDutyPage } from '@backstage/plugin-watchful-kenin-portal';

// Adicionar rota
<Route path="/kenin-duty" element={<KeninDutyPage />} />
```

**Editar `app-config.yaml`:**
```yaml
keninduty:
  baseUrl: 'http://localhost:8081'
  refreshInterval: 5000 # ms
  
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

### Passo 3: Executar

```bash
# Terminal 1 - KeninDuty API
cd keninDuty
./run.sh

# Terminal 2 - Backstage
cd backstage-app
yarn dev
```

**Acessar:** `http://localhost:3000/kenin-duty`

---

## 🎮 Como Usar

### 📊 Dashboard Principal

O dashboard oferece uma visão geral do sistema:

- **Estatísticas em Tempo Real**
  - Total de chamadas hoje
  - Taxa de sucesso
  - Sessões ativas
  - Tempo médio de chamadas

- **Alertas Recentes**
  - Últimos alertas recebidos
  - Status das chamadas
  - Providers de origem

- **Times de Plantão**
  - Quem está de plantão agora
  - Próximas trocas de plantão
  - Disponibilidade dos membros

### 👥 Gestão de Times

#### Criar Novo Time

1. **Navegar para aba "Times"**
2. **Clicar em "Novo Time"**
3. **Preencher informações:**
   - Nome do time
   - Descrição
   - Membros (nome, telefone, email, role)

```json
// Exemplo de time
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

#### Gerenciar Membros

- **Adicionar Membro:** Botão "+" na lista de membros
- **Editar Membro:** Clique no ícone de edição
- **Remover Membro:** Clique no ícone de lixeira
- **Reordenar:** Drag & drop para mudar ordem de escalação

### 📅 Escalas de Plantão

#### Criar Escala

1. **Ir para aba "Escalas"**
2. **Selecionar time**
3. **Configurar período:**
   - Data início
   - Data fim
   - Duração do turno (horas)
   - Rotação automática

#### Visualizar Escala

- **Calendário Visual:** Visão mensal/semanal
- **Lista de Turnos:** Lista detalhada por período
- **Quem está de plantão:** Destaque do responsável atual

### 🔔 Gestão de Alertas

#### Configurar Alertas

1. **Aba "Alertas"**
2. **Escolher Provider:**
   - New Relic
   - DataDog
   - Grafana
3. **Configurar Webhook:**
   - URL do webhook
   - Parâmetros específicos
   - Time responsável

#### Histórico de Alertas

- **Filtros:** Por data, provider, status, time
- **Detalhes:** Visualizar payload completo do alerta
- **Ações:** Re-executar chamada, marcar como resolvido

### 📋 Logs em Tempo Real

#### Visualização de Logs

- **Auto-refresh:** Atualização automática a cada 5 segundos
- **Filtros Avançados:**
  - Por nível (INFO, WARN, ERROR)
  - Por categoria (call, webhook, session)
  - Por callId ou sessionId
  - Por período de tempo

#### Tipos de Log

```json
// Log de Chamada Iniciada
{
  "timestamp": "2025-01-08T10:30:00Z",
  "level": "INFO", 
  "category": "call",
  "message": "📞 Chamada iniciada para +5511999999999",
  "callId": "CA1234567890abcdef",
  "sessionId": "session_123456789"
}

// Log de Webhook Recebido
{
  "timestamp": "2025-01-08T10:29:45Z",
  "level": "INFO",
  "category": "webhook", 
  "message": "🔔 Webhook New Relic recebido",
  "provider": "newrelic",
  "alertId": "alert_123"
}

// Log de Erro
{
  "timestamp": "2025-01-08T10:31:15Z",
  "level": "ERROR",
  "category": "call",
  "message": "❌ Erro ao fazer chamada",
  "error": "Twilio API rate limit exceeded",
  "callId": "CA1234567890abcdef"
}
```

### ⚙️ Configurações

#### Configurar Providers

**New Relic:**
- API Key
- Account ID  
- Webhook URL automática

**DataDog:**
- API Key
- App Key
- Webhook URL automática

**Grafana:**
- URL da instância
- Token de autenticação
- Webhook URL automática

#### Configurações do Sistema

- **Intervalo de Refresh:** Frequência de atualização dos dados
- **Timezone:** Fuso horário para exibição
- **Notificações:** Habilitar/desabilitar notificações browser
- **Tema:** Claro/escuro

---

## 📡 Integração com API

### Endpoints Utilizados

O plugin consome os seguintes endpoints da **KeninDuty API**:

#### Teams
```typescript
// Listar times
GET /teams

// Criar time
POST /teams
{
  "name": "DevOps Team",
  "members": [...]
}

// Atualizar time
PUT /teams/{id}

// Deletar time
DELETE /teams/{id}
```

#### Schedules
```typescript
// Listar escalas
GET /schedules?teamId={teamId}

// Criar escala
POST /schedules
{
  "teamId": "team_123",
  "name": "Plantão Janeiro",
  "startDate": "2025-01-01T00:00:00Z",
  "endDate": "2025-01-31T23:59:59Z"
}
```

#### OnCall
```typescript
// Quem está de plantão
GET /oncall/current?teamId={teamId}

// Verificar disponibilidade  
GET /oncall/availability?teamId={teamId}
```

#### Chamadas e Sessões
```typescript
// Estatísticas
GET /stats

// Detalhes da sessão
GET /session/{sessionId}

// Fazer chamada manual
POST /call
{
  "phone": "+5511999999999", 
  "message": "Teste de chamada"
}
```

#### Logs
```typescript
// Logs em tempo real (via polling)
GET /logs/realtime?since={timestamp}
```

### Service Layer

```typescript
// services/KeninDutyService.ts
export class KeninDutyService {
  private baseUrl: string;

  constructor(baseUrl: string) {
    this.baseUrl = baseUrl;
  }

  // Teams
  async getTeams(): Promise<Team[]> {
    const response = await fetch(`${this.baseUrl}/teams`);
    return response.json();
  }

  async createTeam(team: CreateTeamRequest): Promise<Team> {
    const response = await fetch(`${this.baseUrl}/teams`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(team)
    });
    return response.json();
  }

  // Calls
  async makeCall(phone: string, message: string): Promise<CallResult> {
    const response = await fetch(`${this.baseUrl}/call`, {
      method: 'POST', 
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ phone, message })
    });
    return response.json();
  }

  // Stats
  async getStats(): Promise<SystemStats> {
    const response = await fetch(`${this.baseUrl}/stats`);
    return response.json();
  }

  // Real-time logs
  async getLogs(since?: string): Promise<LogEntry[]> {
    const url = since ? 
      `${this.baseUrl}/logs/realtime?since=${since}` : 
      `${this.baseUrl}/logs/realtime`;
    
    const response = await fetch(url);
    return response.json();
  }
}
```

---

## 🎨 Componentes

### Componentes Principais

#### KeninDutyPage
**Componente raiz do plugin**
```tsx
export const KeninDutyPage = () => {
  return (
    <Page themeId="service">
      <Header title="KeninDuty" subtitle="Sistema de Chamadas de Plantão" />
      <Content>
        <Grid container spacing={3}>
          <Grid item xs={12}>
            <Tabs>
              <Tab label="Dashboard" />
              <Tab label="Times" />
              <Tab label="Escalas" />
              <Tab label="Alertas" />
              <Tab label="Logs" />
              <Tab label="Configurações" />
            </Tabs>
          </Grid>
        </Grid>
      </Content>
    </Page>
  );
};
```

#### DashboardCard
**Card de estatísticas do dashboard**
```tsx
interface StatsCardProps {
  title: string;
  value: number | string;
  icon: React.ReactNode;
  color?: 'primary' | 'secondary' | 'error' | 'warning' | 'success';
}

export const StatsCard = ({ title, value, icon, color = 'primary' }: StatsCardProps) => {
  return (
    <Card>
      <CardContent>
        <Box display="flex" alignItems="center">
          <Box color={`${color}.main`} mr={2}>
            {icon}
          </Box>
          <Box>
            <Typography variant="h4" component="div">
              {value}
            </Typography>
            <Typography color="textSecondary">
              {title}
            </Typography>
          </Box>
        </Box>
      </CardContent>
    </Card>
  );
};
```

#### RealTimeLogs
**Componente de logs em tempo real**
```tsx
export const RealTimeLogs = () => {
  const [logs, setLogs] = useState<LogEntry[]>([]);
  const [autoRefresh, setAutoRefresh] = useState(true);

  useEffect(() => {
    if (!autoRefresh) return;

    const interval = setInterval(async () => {
      try {
        const newLogs = await keninDutyService.getLogs();
        setLogs(newLogs);
      } catch (error) {
        console.error('Erro ao buscar logs:', error);
      }
    }, 5000);

    return () => clearInterval(interval);
  }, [autoRefresh]);

  return (
    <Card>
      <CardHeader 
        title="Logs em Tempo Real"
        action={
          <Switch 
            checked={autoRefresh}
            onChange={(e) => setAutoRefresh(e.target.checked)}
          />
        }
      />
      <CardContent>
        <List>
          {logs.map((log, index) => (
            <LogEntry key={index} log={log} />
          ))}
        </List>
      </CardContent>
    </Card>
  );
};
```

#### TeamForm
**Formulário para criar/editar times**
```tsx
interface TeamFormProps {
  team?: Team;
  onSave: (team: CreateTeamRequest) => Promise<void>;
  onCancel: () => void;
}

export const TeamForm = ({ team, onSave, onCancel }: TeamFormProps) => {
  const [formData, setFormData] = useState<CreateTeamRequest>({
    name: team?.name || '',
    description: team?.description || '',
    members: team?.members || []
  });

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    await onSave(formData);
  };

  return (
    <form onSubmit={handleSubmit}>
      <TextField
        label="Nome do Time"
        value={formData.name}
        onChange={(e) => setFormData({ ...formData, name: e.target.value })}
        fullWidth
        required
      />
      
      <TextField
        label="Descrição"
        value={formData.description}
        onChange={(e) => setFormData({ ...formData, description: e.target.value })}
        fullWidth
        multiline
        rows={3}
      />

      <MembersList 
        members={formData.members}
        onChange={(members) => setFormData({ ...formData, members })}
      />

      <Box mt={2}>
        <Button type="submit" variant="contained" color="primary">
          Salvar
        </Button>
        <Button onClick={onCancel} sx={{ ml: 1 }}>
          Cancelar
        </Button>
      </Box>
    </form>
  );
};
```

---

## 🔧 Desenvolvimento

### Estrutura do Projeto

```
watchful-kenin-portal/
├── src/
│   ├── components/           # Componentes React
│   │   ├── KeninDutyPage.tsx
│   │   ├── Dashboard/
│   │   │   ├── DashboardCard.tsx
│   │   │   ├── StatsCard.tsx
│   │   │   └── AlertsTable.tsx
│   │   ├── Teams/
│   │   │   ├── TeamsList.tsx
│   │   │   ├── TeamForm.tsx
│   │   │   └── MembersList.tsx
│   │   ├── Schedules/
│   │   │   ├── ScheduleCalendar.tsx
│   │   │   ├── ScheduleForm.tsx
│   │   │   └── OnCallStatus.tsx
│   │   ├── Logs/
│   │   │   ├── RealTimeLogs.tsx
│   │   │   ├── LogEntry.tsx
│   │   │   └── LogFilters.tsx
│   │   └── Common/
│   │       ├── LoadingSpinner.tsx
│   │       ├── ErrorBoundary.tsx
│   │       └── ConfirmDialog.tsx
│   ├── services/            # Serviços
│   │   ├── KeninDutyService.ts
│   │   ├── WebSocketService.ts
│   │   └── NotificationService.ts
│   ├── types/              # TypeScript types
│   │   ├── Team.ts
│   │   ├── Schedule.ts
│   │   ├── Alert.ts
│   │   └── Log.ts
│   ├── hooks/              # Custom hooks
│   │   ├── useKeninDuty.ts
│   │   ├── useRealTimeLogs.ts
│   │   └── useNotifications.ts
│   └── utils/              # Utilitários
│       ├── formatters.ts
│       ├── validators.ts
│       └── constants.ts
├── package.json
├── tsconfig.json
└── README.md
```

### Scripts de Desenvolvimento

```json
{
  "scripts": {
    "dev": "backstage-cli package start",
    "build": "backstage-cli package build",
    "lint": "backstage-cli package lint",
    "test": "backstage-cli package test",
    "clean": "backstage-cli package clean"
  }
}
```

### Executar em Desenvolvimento

```bash
# Terminal 1 - KeninDuty API
cd keninDuty
./run.sh

# Terminal 2 - Plugin desenvolvimento  
cd watchful-kenin-portal
npm run dev

# Terminal 3 - Backstage
cd backstage-app
yarn dev
```

---

## 🧪 Testes

### Executar Testes

```bash
# Todos os testes
npm test

# Testes com coverage
npm test -- --coverage

# Testes em modo watch
npm test -- --watch
```

### Exemplo de Teste

```typescript
// components/TeamForm.test.tsx
import { render, screen, fireEvent } from '@testing-library/react';
import { TeamForm } from './TeamForm';

describe('TeamForm', () => {
  it('deve renderizar formulário vazio', () => {
    const mockOnSave = jest.fn();
    const mockOnCancel = jest.fn();

    render(<TeamForm onSave={mockOnSave} onCancel={mockOnCancel} />);

    expect(screen.getByLabelText('Nome do Time')).toBeInTheDocument();
    expect(screen.getByLabelText('Descrição')).toBeInTheDocument();
    expect(screen.getByText('Salvar')).toBeInTheDocument();
  });

  it('deve chamar onSave quando formulário é enviado', async () => {
    const mockOnSave = jest.fn();
    const mockOnCancel = jest.fn();

    render(<TeamForm onSave={mockOnSave} onCancel={mockOnCancel} />);

    fireEvent.change(screen.getByLabelText('Nome do Time'), {
      target: { value: 'DevOps Team' }
    });

    fireEvent.click(screen.getByText('Salvar'));

    expect(mockOnSave).toHaveBeenCalledWith({
      name: 'DevOps Team',
      description: '',
      members: []
    });
  });
});
```

---

## 🚀 Deploy

### Build para Produção

```bash
# Build do plugin
npm run build

# Build do Backstage completo
cd backstage-app
yarn build:backend
yarn build
```

### Variáveis de Ambiente

```bash
# .env.production
KENINDUTY_API_URL=https://api.keninduty.com
KENINDUTY_REFRESH_INTERVAL=10000
NODE_ENV=production
```

---

## 🔒 Segurança

### Boas Práticas

- ✅ **Sanitização de Dados:** Todos os inputs são validados
- ✅ **HTTPS Only:** Em produção, usar apenas HTTPS
- ✅ **API Rate Limiting:** Respeitar limites da API KeninDuty
- ✅ **Autenticação:** Integrar com sistema de auth do Backstage

### Validação de Dados

```typescript
// utils/validators.ts
export const validatePhone = (phone: string): boolean => {
  const phoneRegex = /^\+[1-9]\d{1,14}$/;
  return phoneRegex.test(phone);
};

export const validateEmail = (email: string): boolean => {
  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
  return emailRegex.test(email);
};

export const validateTeam = (team: CreateTeamRequest): string[] => {
  const errors: string[] = [];
  
  if (!team.name?.trim()) {
    errors.push('Nome do time é obrigatório');
  }
  
  if (!team.members?.length) {
    errors.push('Time deve ter pelo menos um membro');
  }
  
  team.members?.forEach((member, index) => {
    if (!validatePhone(member.phone)) {
      errors.push(`Telefone inválido para membro ${index + 1}`);
    }
    if (!validateEmail(member.email)) {
      errors.push(`Email inválido para membro ${index + 1}`);
    }
  });
  
  return errors;
};
```

---

## 🤝 Contribuição

### Como Contribuir

1. **Fork** do projeto
2. **Clone** seu fork
3. **Crie** uma branch (`git checkout -b feature/nova-feature`)
4. **Desenvolva** sua feature
5. **Teste** suas mudanças
6. **Commit** (`git commit -am 'Add: nova feature'`)
7. **Push** (`git push origin feature/nova-feature`)
8. **Abra** um Pull Request

### Padrões de Código

- **TypeScript** para tipagem forte
- **ESLint** + **Prettier** para formatação
- **Material-UI** para componentes
- **React Hooks** para estado
- **Testing Library** para testes

---

## 📄 Licença

Este projeto está sob a licença MIT. Veja o arquivo [LICENSE](LICENSE) para detalhes.

---

## 🆘 Suporte

- **GitHub Issues:** [github.com/kenissongmelo/watchful-kenin-portal/issues](https://github.com/kenissongmelo/watchful-kenin-portal/issues)
- **Email:** kenissonmelo@email.com
- **Backstage Discord:** [discord.gg/backstage](https://discord.gg/backstage)

---

**🌟 Se este plugin te ajudou, considere dar uma estrela no GitHub!**