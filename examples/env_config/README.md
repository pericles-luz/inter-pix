# Exemplo: Configuração via arquivo .env

Este exemplo demonstra como usar o SDK Inter Pix com configuração via arquivo `.env`.

## Configuração

1. **Copie o arquivo .env.example** da raiz do projeto:
   ```bash
   cp ../../.env.example .env
   ```

2. **Preencha suas credenciais** no arquivo `.env`:
   ```env
   INTER_PIX_CLIENT_ID=seu-client-id-aqui
   INTER_PIX_CLIENT_SECRET=seu-client-secret-aqui
   INTER_PIX_CERT_PATH=/caminho/para/certificado.crt
   INTER_PIX_KEY_PATH=/caminho/para/chave.key
   INTER_PIX_ENVIRONMENT=sandbox
   ```

3. **Atualize o código** com sua chave Pix:
   - Abra o arquivo `main.go`
   - Localize a linha com `Chave: "sua-chave-pix-aqui"`
   - Substitua por sua chave Pix real (CPF, email, telefone, ou chave aleatória)

## Executar

```bash
go run main.go
```

## Opções de configuração

O arquivo `.env` suporta as seguintes variáveis:

### Obrigatórias
- `INTER_PIX_CLIENT_ID`: Client ID do OAuth 2.0
- `INTER_PIX_CLIENT_SECRET`: Client Secret do OAuth 2.0
- `INTER_PIX_CERT_PATH`: Caminho para o certificado (.crt ou .pem)
- `INTER_PIX_KEY_PATH`: Caminho para a chave privada (.key ou .pem)

### Opcionais
- `INTER_PIX_ENVIRONMENT`: Ambiente da API (`sandbox` ou `production`, padrão: `sandbox`)
- `INTER_PIX_HTTP_TIMEOUT`: Timeout para requisições HTTP (padrão: `30s`)
- `INTER_PIX_MAX_RETRIES`: Número máximo de tentativas (padrão: `3`)
- `INTER_PIX_MIN_RETRY_DELAY`: Delay mínimo entre tentativas (padrão: `1000ms`)
- `INTER_PIX_MAX_RETRY_DELAY`: Delay máximo entre tentativas (padrão: `1500ms`)
- `INTER_PIX_SCOPES`: Escopos OAuth personalizados separados por vírgula

## Formas de uso

### Opção 1: Arquivo .env padrão
```go
client, err := interpix.NewClientFromEnv()
```

### Opção 2: Arquivo .env customizado
```go
client, err := interpix.NewClientFromEnv(".env.production")
```

### Opção 3: Carregamento manual
```go
if err := interpix.LoadEnv(); err != nil {
    log.Printf("Aviso: %v", err)
}

cfg, err := interpix.LoadConfigFromEnv()
if err != nil {
    log.Fatal(err)
}

// Modificar cfg se necessário antes de criar o cliente
client, err := interpix.NewClient(
    interpix.WithCredentials(cfg.ClientID, cfg.ClientSecret),
    interpix.WithCertificate(cfg.CertPath, cfg.KeyPath),
    interpix.WithEnvironment(cfg.Environment),
)
```

## Segurança

⚠️ **IMPORTANTE**: Nunca commite seu arquivo `.env` no repositório Git!

O arquivo `.env` já está incluído no `.gitignore` para prevenir commits acidentais.
