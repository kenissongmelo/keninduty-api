#!/bin/bash

# =====================================================
# KeninDuty - Script de Execução
# =====================================================
# Este script configura todas as variáveis de ambiente
# necessárias e executa o projeto KeninDuty
# =====================================================

echo "🚀 Iniciando KeninDuty..."
echo "================================"

# =====================================================
# CONFIGURAÇÕES DO SERVIDOR
# =====================================================
export SERVER_PORT=8081

# =====================================================
# CONFIGURAÇÕES DO TWILIO
# =====================================================
# ⚠️  CONFIGURE SUAS CREDENCIAIS AQUI:
export TWILIO_ACCOUNT_SID="your_twilio_account_sid_here"
export TWILIO_AUTH_TOKEN="your_twilio_auth_token_here"
export TWILIO_PHONE_NUMBER="+1234567890"

# =====================================================
# CONFIGURAÇÕES DO GOOGLE CLOUD
# =====================================================
export GOOGLE_CLOUD_PROJECT="beta-teste"
export GOOGLE_CLOUD_BUCKET="keninduty"
export GOOGLE_APPLICATION_CREDENTIALS="service-account.json"

# =====================================================
# CONFIGURAÇÕES DE NGROK (PARA WEBHOOKS)
# =====================================================
# ⚠️  Configure quando tiver ngrok rodando:
export NGROK_URL="https://6b10f9749654.ngrok-free.app"
# Exemplo: export NGROK_URL="https://abc123.ngrok.io"

# =====================================================
# CONFIGURAÇÕES DO BACKSTAGE
# =====================================================
export BACKSTAGE_INTEGRATION_ENABLED=false
export BACKSTAGE_BASE_URL="http://localhost:7007"
export BACKSTAGE_WEBHOOK_URL="http://localhost:7007/api/keninduty/webhook/call-status"

# =====================================================
# CONFIGURAÇÕES DO BANCO DE DADOS
# =====================================================
# Opções: memory, backstage
export KENINDUTY_DATABASE_TYPE="memory"

# =====================================================
# CONFIGURAÇÕES DE RETRY (APENAS PARA MEMORY DB)
# =====================================================
export MAX_RETRIES=3
export RETRY_DELAY_SECONDS=30

# =====================================================
# CONFIGURAÇÕES DE CALLBACK
# =====================================================
export DEFAULT_PHONE="+5511999999999"
export CALLBACK_URL="http://localhost:7007/api/keninduty/callback/call-status"

# =====================================================
# VERIFICAÇÕES PRÉ-EXECUÇÃO
# =====================================================
echo "📋 Verificando configurações..."

# Verificar se a porta está livre
if lsof -Pi :$SERVER_PORT -sTCP:LISTEN -t >/dev/null ; then
    echo "❌ Erro: Porta $SERVER_PORT já está em uso!"
    echo "💡 Processo usando a porta:"
    lsof -Pi :$SERVER_PORT -sTCP:LISTEN
    echo ""
    echo "💡 Para matar o processo:"
    echo "   kill -9 \$(lsof -ti:$SERVER_PORT)"
    echo ""
    read -p "❓ Deseja matar o processo e continuar? (y/n): " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        echo "🔄 Matando processo na porta $SERVER_PORT..."
        kill -9 $(lsof -ti:$SERVER_PORT) 2>/dev/null
        sleep 2
    else
        echo "❌ Execução cancelada."
        exit 1
    fi
fi

# Verificar se go está instalado
if ! command -v go &> /dev/null; then
    echo "❌ Erro: Go não está instalado!"
    echo "💡 Instale o Go: https://golang.org/doc/install"
    exit 1
fi

# Verificar se main.go existe
if [ ! -f "main.go" ]; then
    echo "❌ Erro: main.go não encontrado!"
    echo "💡 Execute este script no diretório do projeto KeninDuty"
    exit 1
fi

# =====================================================
# INFORMAÇÕES DE CONFIGURAÇÃO
# =====================================================
echo ""
echo "📊 Configurações atuais:"
echo "   🔌 Porta: $SERVER_PORT"
echo "   📱 Twilio SID: ${TWILIO_ACCOUNT_SID:0:8}..."
echo "   📱 Twilio Phone: $TWILIO_PHONE_NUMBER"
echo "   ☁️  Google Project: $GOOGLE_CLOUD_PROJECT"
echo "   🪣 Google Bucket: $GOOGLE_CLOUD_BUCKET"
echo "   🌐 Ngrok URL: ${NGROK_URL:-'(não configurado)'}"
echo "   🗄️  Database: $KENINDUTY_DATABASE_TYPE"
echo "   🔄 Max Retries: $MAX_RETRIES"
echo ""

# =====================================================
# AVISOS IMPORTANTES
# =====================================================
if [ "$TWILIO_ACCOUNT_SID" = "your_twilio_account_sid_here" ]; then
    echo "⚠️  AVISO: Configure suas credenciais do Twilio no script!"
    echo "💡 Edite run.sh e altere TWILIO_ACCOUNT_SID e TWILIO_AUTH_TOKEN"
    echo ""
fi

if [ -z "$NGROK_URL" ]; then
    echo "⚠️  AVISO: NGROK_URL não configurado!"
    echo "💡 Webhooks da Twilio não funcionarão sem ngrok público"
    echo "💡 Para configurar:"
    echo "   1. Instale ngrok: brew install ngrok"
    echo "   2. Execute: ngrok http $SERVER_PORT"
    echo "   3. Configure NGROK_URL no script com a URL gerada"
    echo ""
fi

# =====================================================
# DOWNLOAD DE DEPENDÊNCIAS
# =====================================================
echo "📦 Baixando dependências..."
if ! go mod download; then
    echo "❌ Erro ao baixar dependências!"
    exit 1
fi

# =====================================================
# EXECUÇÃO DO PROJETO
# =====================================================
echo ""
echo "🚀 Iniciando servidor KeninDuty..."
echo "📍 URL: http://localhost:$SERVER_PORT"
echo "📚 Swagger: http://localhost:$SERVER_PORT/swagger/index.html"
echo "📊 Stats: http://localhost:$SERVER_PORT/stats"
echo ""
echo "💡 Para parar o servidor: Ctrl+C"
echo "================================"
echo ""

# Executar o projeto
go run main.go

# =====================================================
# LIMPEZA (EXECUTADO QUANDO O SCRIPT É INTERROMPIDO)
# =====================================================
cleanup() {
    echo ""
    echo "🛑 Parando servidor..."
    echo "✅ KeninDuty finalizado."
}

# Registrar função de limpeza
trap cleanup EXIT 