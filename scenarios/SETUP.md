# Guia de Configuração - Cenários de Teste

Este guia explica como configurar o ambiente para executar os cenários de teste do SDK Inter Pix.

## Pré-requisitos

- Go 1.24.5 ou superior
- Conta no Banco Inter com acesso ao portal de desenvolvedores
- Credenciais de sandbox configuradas
- Certificado digital para autenticação mTLS

## Passo a Passo

### 1. Obter Credenciais do Banco Inter

#### 1.1. Acesse o Portal do Desenvolvedor

1. Acesse: https://developers.inter.co/
2. Faça login com sua conta do Banco Inter
3. Navegue até a seção **"Minhas Aplicações"**

#### 1.2. Crie uma Aplicação (se ainda não tiver)

1. Clique em **"Nova Aplicação"**
2. Preencha:
   - **Nome**: Ex: "Inter Pix SDK - Testes"
   - **Descrição**: "Aplicação para testar integração Pix"
   - **Ambiente**: Selecione **"Sandbox"**
3. Selecione os escopos necessários:
   - `cob.read` - Ler cobranças
   - `cob.write` - Criar e modificar cobranças
   - `pix.read` - Ler informações Pix
   - `pix.write` - Realizar operações Pix

#### 1.3. Obtenha as Credenciais

Após criar a aplicação, você receberá:
- **Client ID**: Identificador único da aplicação
- **Client Secret**: Chave secreta para autenticação

⚠️ **IMPORTANTE**: Guarde o Client Secret em local seguro. Ele é exibido apenas uma vez.

### 2. Configurar Certificado Digital

#### 2.1. Obtenha o Certificado

O Banco Inter requer autenticação mTLS (mutual TLS):

1. No portal do desenvolvedor, vá em **"Certificados"**
2. Faça download do certificado para sandbox
3. Você receberá:
   - `certificate.crt` - Certificado público
   - `private.key` - Chave privada

#### 2.2. Armazene os Certificados

Crie um diretório seguro para os certificados:

```bash
# Do diretório raiz do projeto
mkdir -p certs
chmod 700 certs

# Mova os certificados para lá
mv /path/to/certificate.crt certs/
mv /path/to/private.key certs/
chmod 600 certs/*
```

⚠️ **SEGURANÇA**: Nunca commite certificados no git! O diretório `certs/` já está no `.gitignore`.

### 3. Cadastrar Chave Pix

Para criar cobranças, você precisa de uma chave Pix cadastrada:

#### 3.1. No Portal do Inter

1. Acesse sua conta sandbox no portal
2. Vá em **"Pix"** → **"Minhas Chaves"**
3. Cadastre uma chave Pix:
   - **Tipo**: CPF, CNPJ, Email, Telefone ou Aleatória
   - **Valor**: Sua chave (ex: CPF 12345678909 para testes)

#### 3.2. Chaves de Teste Comuns

No ambiente sandbox, você pode usar:
- **CPF**: 12345678909
- **CNPJ**: 12345678000195
- **Email**: teste@exemplo.com.br
- **Telefone**: +5511999999999
- **Chave Aleatória**: Gerada pelo sistema

### 4. Configurar Arquivo .env

#### 4.1. Copie o Template

```bash
# Do diretório raiz do projeto
cp .env.example .env
```

#### 4.2. Preencha as Variáveis

Edite o arquivo `.env` com suas credenciais:

```env
# Credenciais da aplicação no Banco Inter
INTER_PIX_CLIENT_ID=seu-client-id-aqui
INTER_PIX_CLIENT_SECRET=seu-client-secret-aqui

# Caminhos dos certificados (caminhos absolutos ou relativos ao projeto)
INTER_PIX_CERT_PATH=./certs/certificate.crt
INTER_PIX_KEY_PATH=./certs/private.key

# Ambiente (sandbox ou production)
# SEMPRE use sandbox para testes!
INTER_PIX_ENVIRONMENT=sandbox

# Sua chave Pix cadastrada no ambiente sandbox
INTER_PIX_KEY=sua-chave-pix-aqui

# Opcional: Ativar logs de debug
# INTER_PIX_DEBUG=true
```

#### 4.3. Exemplo de .env Preenchido

```env
INTER_PIX_CLIENT_ID=a1b2c3d4-e5f6-7890-abcd-ef1234567890
INTER_PIX_CLIENT_SECRET=s3cr3t_k3y_h3r3_d0_n0t_sh4r3
INTER_PIX_CERT_PATH=./certs/certificate.crt
INTER_PIX_KEY_PATH=./certs/private.key
INTER_PIX_ENVIRONMENT=sandbox
INTER_PIX_KEY=12345678909
```

### 5. Validar Configuração

#### 5.1. Verificar Variáveis de Ambiente

```bash
# Verificar se o .env está sendo carregado corretamente
go run examples/env_config/main.go
```

Saída esperada:
```
✓ Cliente configurado com sucesso via .env
  Environment: sandbox
  Base URL: https://cdpj-sandbox.partners.uatinter.co
  Certificate: configured
```

#### 5.2. Testar Autenticação

```bash
# Executar um cenário simples de teste
cd scenarios/cobranca/01_create_simple
go run main.go
```

Se a configuração estiver correta, você verá:
```
=====================================
Cenário: 01_create_simple
Descrição: Criar uma cobrança Pix simples
Categoria: Happy Path
=====================================

Passo 1: Criar cobrança...
✓ Cobrança criada com sucesso
  TxID: abc123...
  Status: ATIVA
```

## Variáveis de Ambiente Disponíveis

| Variável | Obrigatório | Descrição | Exemplo |
|----------|-------------|-----------|---------|
| `INTER_PIX_CLIENT_ID` | ✅ Sim | Client ID da aplicação | `a1b2c3d4-e5f6-7890...` |
| `INTER_PIX_CLIENT_SECRET` | ✅ Sim | Client Secret da aplicação | `s3cr3t_k3y...` |
| `INTER_PIX_CERT_PATH` | ✅ Sim | Caminho do certificado público | `./certs/certificate.crt` |
| `INTER_PIX_KEY_PATH` | ✅ Sim | Caminho da chave privada | `./certs/private.key` |
| `INTER_PIX_ENVIRONMENT` | ✅ Sim | Ambiente (sandbox/production) | `sandbox` |
| `INTER_PIX_KEY` | ✅ Sim | Chave Pix para criar cobranças | `12345678909` |
| `INTER_PIX_DEBUG` | ❌ Não | Ativar logs detalhados | `true` |

## Ambientes Disponíveis

### Sandbox (Testes)

- **URL Base**: https://cdpj-sandbox.partners.uatinter.co
- **Uso**: Desenvolvimento e testes
- **Dados**: Fictícios, não afetam produção
- **Rate Limit**: Mais permissivo
- **Credenciais**: Específicas do ambiente sandbox

### Production (Produção)

- **URL Base**: https://cdpj.partners.bancointer.com.br
- **Uso**: Operações reais
- **Dados**: Transações reais com dinheiro real
- **Rate Limit**: Limitado conforme contrato
- **Credenciais**: Diferentes do sandbox

⚠️ **ATENÇÃO**: Os cenários deste projeto são **EXCLUSIVOS PARA SANDBOX**. Nunca execute em produção sem adaptações e autorização adequada.

## Solução de Problemas

### Problema: "Erro ao criar cliente"

**Sintoma**: Erro ao executar `NewClientFromEnv()`

**Causas Possíveis**:
1. Arquivo `.env` não existe
2. Arquivo `.env` está em diretório errado
3. Variáveis obrigatórias faltando

**Solução**:
```bash
# Verifique se o .env existe
ls -la .env

# Verifique o conteúdo (sem expor secrets)
cat .env | grep -v SECRET

# Certifique-se de estar no diretório raiz do projeto
pwd  # Deve mostrar: /caminho/para/inter-pix
```

### Problema: "Falha de autenticação"

**Sintoma**: Erro 401 ou 403 ao fazer requisições

**Causas Possíveis**:
1. Client ID ou Client Secret incorretos
2. Certificados inválidos ou expirados
3. Escopo insuficiente na aplicação
4. Usando credenciais de produção no sandbox (ou vice-versa)

**Solução**:
1. Valide as credenciais no portal do desenvolvedor
2. Verifique se os certificados não expiraram
3. Confirme que a aplicação tem os escopos necessários:
   - `cob.read`, `cob.write`, `pix.read`, `pix.write`
4. Certifique-se de usar credenciais do mesmo ambiente configurado

### Problema: "Certificado não encontrado"

**Sintoma**: Erro ao carregar `INTER_PIX_CERT_PATH` ou `INTER_PIX_KEY_PATH`

**Causas Possíveis**:
1. Caminho do certificado incorreto
2. Arquivo não existe no local especificado
3. Permissões de leitura insuficientes

**Solução**:
```bash
# Verifique se os certificados existem
ls -la certs/certificate.crt certs/private.key

# Verifique as permissões
chmod 600 certs/*

# Use caminho absoluto se relativo não funcionar
INTER_PIX_CERT_PATH=/home/usuario/projeto/certs/certificate.crt
```

### Problema: "INTER_PIX_KEY não configurada"

**Sintoma**: Cenário falha com erro sobre chave Pix

**Causas Possíveis**:
1. Variável `INTER_PIX_KEY` não definida no `.env`
2. Chave Pix não cadastrada no ambiente sandbox

**Solução**:
1. Adicione `INTER_PIX_KEY=sua-chave` no `.env`
2. Cadastre a chave Pix no portal do desenvolvedor (ambiente sandbox)
3. Aguarde alguns minutos após o cadastro

### Problema: "Rate limit exceeded"

**Sintoma**: Erro 429 - Too Many Requests

**Causas Possíveis**:
1. Muitas requisições em curto período
2. Executou o script `run_all_*.sh` múltiplas vezes

**Solução**:
1. Aguarde 5-10 minutos antes de tentar novamente
2. Execute cenários individuais ao invés do batch
3. O script `run_all_cobranca.sh` já inclui delays entre cenários

### Problema: Certificados Inválidos

**Sintoma**: Erro SSL/TLS durante handshake

**Causas Possíveis**:
1. Certificado expirado
2. Certificado de produção usado no sandbox
3. Arquivo corrompido

**Solução**:
1. Faça download novamente dos certificados no portal
2. Confirme que está usando certificados do ambiente correto (sandbox)
3. Verifique a integridade dos arquivos:
```bash
# Verificar certificado
openssl x509 -in certs/certificate.crt -text -noout

# Verificar chave privada
openssl rsa -in certs/private.key -check
```

### Problema: "Chave Pix inválida"

**Sintoma**: Erro ao criar cobrança com chave Pix

**Causas Possíveis**:
1. Chave não cadastrada no ambiente
2. Formato da chave incorreto
3. Chave pertence a outra conta

**Solução**:
1. Verifique o cadastro da chave no portal
2. Confirme o formato:
   - CPF: 11 dígitos numéricos (sem pontos ou hífens)
   - CNPJ: 14 dígitos numéricos
   - Email: formato válido de email
   - Telefone: formato E.164 (+5511999999999)
3. Use a mesma chave cadastrada na sua conta sandbox

## Debugging Avançado

### Ativar Logs Detalhados

Adicione ao `.env`:

```env
INTER_PIX_DEBUG=true
```

Ou exporte antes de executar:

```bash
export INTER_PIX_DEBUG=true
go run main.go
```

### Capturar Requisições HTTP

Use o proxy mitmproxy para inspecionar requisições:

```bash
# Instale o mitmproxy
sudo apt install mitmproxy  # ou pip install mitmproxy

# Execute
mitmproxy -p 8080

# Configure proxy no SDK (adicionar ao código se necessário)
```

### Verificar Conectividade

```bash
# Teste a conectividade com a API
curl -v https://cdpj-sandbox.partners.uatinter.co/health

# Teste com seu certificado
curl -v --cert certs/certificate.crt --key certs/private.key \
  https://cdpj-sandbox.partners.uatinter.co/health
```

## Segurança

### Boas Práticas

1. **Nunca commite** credenciais ou certificados no git
2. **Use `.env`** para todas as configurações sensíveis
3. **Rotacione secrets** periodicamente
4. **Limite permissões** dos arquivos de certificado (`chmod 600`)
5. **Use sandbox** para todos os testes, nunca produção

### Arquivo .gitignore

Certifique-se de que seu `.gitignore` inclui:

```gitignore
# Configurações locais
.env
.env.local

# Certificados
certs/
*.crt
*.key
*.pem

# Chaves privadas
*private*
*secret*
```

## Próximos Passos

Após configurar o ambiente:

1. ✅ Execute o exemplo básico: `examples/create_charge/`
2. ✅ Execute o cenário simples: `scenarios/cobranca/01_create_simple/`
3. ✅ Explore outros cenários conforme necessidade
4. ✅ Consulte [`README.md`](./README.md) para lista completa de cenários

## Recursos Adicionais

- [Portal do Desenvolvedor Inter](https://developers.inter.co/)
- [Documentação da API Pix](https://developers.inter.co/references/pix)
- [FAQ do Banco Inter](https://developers.inter.co/faq)
- [Status da API](https://status.bancointer.com.br/)

## Suporte

Para problemas com:
- **SDK Inter Pix**: Abra uma issue no repositório do projeto
- **Credenciais/Certificados**: Entre em contato com o suporte do Banco Inter
- **API do Inter**: Consulte o portal de desenvolvedores ou suporte técnico
