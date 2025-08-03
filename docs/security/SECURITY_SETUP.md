# 🔒 Configuração de Segurança - KeninDuty

## ⚠️ IMPORTANTE: Antes de Publicar no GitHub

Este guia garante que você não publique **credenciais, tokens ou secrets** no repositório público.

## 🚫 Arquivos que NUNCA devem ser commitados

### Credenciais e Secrets
- `.env` - variáveis de ambiente com credenciais
- `service-account.json` - chaves do Google Cloud ⚠️ **REMOVIDO POR SEGURANÇA**
- `service-account-key.json` - chaves alternativas do Google Cloud
- `*.key` - chaves privadas
- `*.pem` - certificados
- `*.json.credentials` - outros arquivos de credenciais
- Qualquer arquivo com credenciais reais

### Configurações Locais
- `.vscode/` - configurações do VS Code (podem conter credenciais)
- `.idea/` - configurações do IntelliJ
- `*.log` - logs que podem conter dados sensíveis

## ✅ Verificação de Segurança

Execute antes de fazer commit:

```bash
# Verificar se não há arquivos sensíveis sendo rastreados
git status --porcelain | grep -E "\.env|\.vscode|service-account|\.key|\.pem"

# Se retornar algum arquivo, remova do Git:
git rm --cached arquivo-sensivel
```

## 🛠️ Configuração Local Segura

### 1. Arquivo `.vscode/launch.json` (Exemplo)

**⚠️ NUNCA commitie credenciais reais. Use este modelo:**

```json
{
  "version": "0.2.0",
  "configurations": [
    {
      "name": "Debug KeninDuty",
      "type": "go",
      "request": "launch",
      "mode": "auto",
      "program": "${workspaceFolder}/main.go",
      "env": {
        "TWILIO_ACCOUNT_SID": "ACxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
        "TWILIO_AUTH_TOKEN": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
        "TWILIO_PHONE_NUMBER": "+1234567890",
        "SERVER_PORT": "8081",
        "GOOGLE_CLOUD_BUCKET": "your-bucket-name",
        "GOOGLE_APPLICATION_CREDENTIALS": "${workspaceFolder}/service-account.json",
        "GOOGLE_CLOUD_PROJECT": "your-project-id",
        "NGROK_URL": "https://your-ngrok-url.ngrok.app",
        "KENINDUTY_DATABASE_TYPE": "memory",
        "MAX_RETRIES": "3",
        "RETRY_DELAY_SECONDS": "30"
      }
    }
  ]
}
```

### 2. Variáveis de Ambiente (.env)

Crie um arquivo `.env` local (não commitado):

```bash
# Twilio
TWILIO_ACCOUNT_SID=ACxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
TWILIO_AUTH_TOKEN=xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
TWILIO_PHONE_NUMBER=+1234567890

# Google Cloud
GOOGLE_APPLICATION_CREDENTIALS=service-account.json
GOOGLE_CLOUD_PROJECT=your-project-id
GOOGLE_CLOUD_BUCKET=your-bucket-name

# Servidor
SERVER_PORT=8081
NGROK_URL=https://your-ngrok-url.ngrok.app

# Database
KENINDUTY_DATABASE_TYPE=memory
MAX_RETRIES=3
RETRY_DELAY_SECONDS=30
```

### 3. Service Account Google Cloud

1. Baixe sua chave de service account como `service-account.json`
2. Coloque na raiz do projeto
3. **Nunca commitie este arquivo** (já está no .gitignore)

## 🔍 Como Obter Credenciais

### Twilio
1. Acesse [console.twilio.com](https://console.twilio.com)
2. Copie **Account SID** e **Auth Token**
3. Configure um número de telefone

### Google Cloud
1. Acesse [console.cloud.google.com](https://console.cloud.google.com)
2. Crie um service account
3. Baixe a chave JSON
4. Ative APIs: Cloud Storage, Text-to-Speech

### ngrok
1. Instale ngrok: `brew install ngrok` (macOS)
2. Configure: `ngrok config add-authtoken SEU_TOKEN`
3. Execute: `ngrok http 8081`

## ⚡ Setup Rápido

```bash
# 1. Clone o projeto
git clone https://github.com/seu-usuario/keninDuty

# 2. Copie o exemplo de ambiente
cp env.example .env

# 3. Configure suas credenciais no .env

# 4. Configure .vscode/launch.json (use o exemplo acima)

# 5. Execute o projeto
./run.sh
```

## 🚨 Verificação Final

Antes de fazer push, confirme:

- [ ] Arquivo `.env` não está sendo commitado
- [ ] Diretório `.vscode/` não está sendo commitado  
- [ ] Arquivo `service-account.json` não está sendo commitado
- [ ] Executei `git status` e não vejo credenciais
- [ ] Todos os exemplos na documentação usam placeholders (xxx...)

## 🆘 Se Commitou Credenciais por Engano

```bash
# Remover arquivo do último commit
git reset HEAD~1 arquivo-com-credencial

# Reescrever histórico (CUIDADO!)
git filter-branch --force --index-filter \
'git rm --cached --ignore-unmatch arquivo-com-credencial' \
--prune-empty --tag-name-filter cat -- --all

# Forçar push (após backup!)
git push origin --force --all
```

**⚠️ IMPORTANTE**: Se credenciais foram expostas publicamente, **revogue-as imediatamente** nos respectivos serviços!

---

## 📞 Suporte

- **Twilio**: [support.twilio.com](https://support.twilio.com)
- **Google Cloud**: [cloud.google.com/support](https://cloud.google.com/support)
- **Projeto**: Abra uma issue no GitHub (sem credenciais!)