# 📚 Documentação do KeninDuty

Bem-vindo à documentação completa do **KeninDuty** - Sistema de Chamadas Automáticas para Alertas.

## 📋 Índice da Documentação

### 🚀 **Começando**
- **[📖 README Principal](../README.md)** - Visão geral do projeto
- **[⚙️ Setup Completo](setup/SETUP_COMPLETO.md)** - Instalação e configuração detalhada
- **[🔧 Script de Execução](setup/run.sh)** - Script automatizado para desenvolvimento

### 🛡️ **Segurança**
- **[🔒 Configuração de Segurança](security/SECURITY_SETUP.md)** - Guia completo de segurança
- **[✅ Auditoria de Segurança](security/SEGURANCA_VALIDADA.md)** - Relatório de validação

### 🔌 **API e Integração**
- **[📡 Documentação da API](api/API_DOCUMENTATION.md)** - Endpoints, exemplos e referência completa
- **[🔗 Guia de Integração](integration/INTEGRATION_GUIDE.md)** - Como integrar com Backstage
- **[🎛️ Plugin Backstage](integration/PLUGIN_DOCUMENTATION.md)** - Documentação do frontend

### ⚙️ **Configuração e Setup**
- **[📄 Variáveis de Ambiente](setup/env.example)** - Exemplo de configuração
- **[🔑 Service Account](setup/service-account.json.example)** - Exemplo seguro para Google Cloud

### 📊 **API Reference**
- **[📋 Swagger JSON](swagger.json)** - Especificação OpenAPI
- **[📝 Swagger YAML](swagger.yaml)** - Especificação OpenAPI em YAML
- **[💻 Swagger UI](../main.go#L200)** - Interface interativa: `http://localhost:8081/swagger/index.html`

## 🏗️ Estrutura do Projeto

```
keninDuty/
├── 📁 docs/                    # 📚 Toda a documentação
│   ├── 📁 api/                 # 📡 Documentação da API
│   ├── 📁 integration/         # 🔗 Guias de integração
│   ├── 📁 security/            # 🛡️ Documentação de segurança
│   ├── 📁 setup/               # ⚙️ Arquivos de configuração
│   └── 📄 README.md            # 📋 Este índice
├── 📁 handlers/                # 🎯 Handlers da API
├── 📁 services/                # 🔧 Lógica de negócio
├── 📁 models/                  # 📊 Modelos de dados
├── 📁 providers/               # 🔌 Integrações externas
├── 📁 config/                  # ⚙️ Configurações
└── 📄 README.md                # 🏠 Página principal
```

## 🎯 Quick Links

| Ação | Link | Descrição |
|------|------|-----------|
| 🚀 **Setup Rápido** | [`docs/setup/run.sh`](setup/run.sh) | Script para executar o projeto |
| 🔒 **Segurança** | [`docs/security/SECURITY_SETUP.md`](security/SECURITY_SETUP.md) | Configuração segura |
| 📡 **API** | [`docs/api/API_DOCUMENTATION.md`](api/API_DOCUMENTATION.md) | Documentação completa da API |
| 🔗 **Integração** | [`docs/integration/INTEGRATION_GUIDE.md`](integration/INTEGRATION_GUIDE.md) | Como integrar com Backstage |
| 🎛️ **Frontend** | [`docs/integration/PLUGIN_DOCUMENTATION.md`](integration/PLUGIN_DOCUMENTATION.md) | Plugin para Backstage |

## 🌟 Funcionalidades Principais

- ✅ **Chamadas Automáticas** - Via Twilio com Google TTS
- ✅ **Webhooks Múltiplos** - New Relic, DataDog, Grafana
- ✅ **Gestão de Times** - Escalas e plantões automatizados
- ✅ **Interface Visual** - Plugin para Backstage
- ✅ **Segurança** - Configuração segura para produção

## 🆘 Precisa de Ajuda?

1. 📖 **Leia a documentação** - Comece pelo [README principal](../README.md)
2. 🔍 **Procure na API** - Use a [documentação da API](api/API_DOCUMENTATION.md)
3. 🛡️ **Problemas de segurança?** - Veja o [guia de segurança](security/SECURITY_SETUP.md)
4. 🔗 **Integração?** - Consulte o [guia de integração](integration/INTEGRATION_GUIDE.md)

## 📞 Suporte

- **GitHub Issues**: Para bugs e solicitações de features
- **Documentação**: Para dúvidas sobre configuração
- **Segurança**: Consulte sempre o guia de segurança antes de publicar

---

**📝 Última atualização**: Agosto 2024  
**🏷️ Versão**: 1.0.0  
**👨‍💻 Desenvolvido por**: Kenissom Melo