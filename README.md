# Inter Pix SDK for Go

SDK em Go para integração com a API Pix do Banco Inter. Fornece uma interface simplificada para realizar operações Pix como criar cobranças, processar pagamentos e gerenciar transações.

## Características

- ✅ **Autenticação OAuth 2.0** com mTLS (mutual TLS)
- ✅ **Configuração via arquivo .env** para fácil gerenciamento de credenciais
- ✅ **Retry automático** com 3 tentativas e intervalos aleatórios de 1000-1500ms
- ✅ **Cache de tokens** para minimizar requisições de autenticação
- ✅ **Suporte a Context** para timeout e cancelamento
- ✅ **Thread-safe** com cache de tokens protegido por mutex
- ✅ **Dependências mínimas** - apenas godotenv para .env
- ✅ **Ambientes Sandbox e Produção**

## API Pix Suportadas

### Pix Cobrança (Implementado)
- ✅ Criar cobrança imediata
- ✅ Consultar cobrança
- ✅ Listar cobranças
- ✅ Atualizar cobrança
- ✅ Cancelar cobrança
- ✅ Geração de QR Code e código Pix Copia e Cola

### Pix Pagamento (Em desenvolvimento)
- Realizar pagamentos Pix
- Consultar pagamentos

### Pix Automático (Em desenvolvimento)
- Gerenciar pagamentos recorrentes

## Instalação

```bash
go get github.com/pericles-luz/inter-pix
```

## Configuração

Antes de usar o SDK, você precisa:

1. **Criar uma aplicação** no [Portal de Desenvolvedores do Banco Inter](https://developers.inter.co)
2. **Obter credenciais OAuth 2.0** (Client ID e Client Secret)
3. **Baixar certificados** (certificado cliente e chave privada em formato PEM)
4. **Configurar sua chave Pix**

## Uso Básico

```go
package main

import (
    "context"
    "fmt"
    "log"

    interpix "github.com/pericles-luz/inter-pix"
    "github.com/pericles-luz/inter-pix/pix/cobranca"
)

func main() {
    // Criar cliente com credenciais
    client, err := interpix.NewClient(
        interpix.WithCredentials("seu-client-id", "seu-client-secret"),
        interpix.WithCertificate("path/to/cert.pem", "path/to/key.pem"),
        interpix.WithEnvironment(interpix.Sandbox),
    )
    if err != nil {
        log.Fatal(err)
    }
    defer client.Close()

    ctx := context.Background()

    // Criar uma cobrança Pix
    charge, err := client.Cobranca.CreateCharge(ctx, &cobranca.CreateChargeRequest{
        Calendario: cobranca.Calendario{
            Expiracao: 3600, // 1 hora
        },
        Devedor: &cobranca.Devedor{
            CPF:  "12345678909",
            Nome: "João Silva",
        },
        Valor: cobranca.Valor{
            Original: "100.00",
        },
        Chave: "sua-chave-pix@example.com",
        SolicitacaoPagador: "Pagamento de serviço",
    })

    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Cobrança criada! TxID: %s\n", charge.TxID)
    fmt.Printf("Pix Copia e Cola: %s\n", charge.PixCopiaECola)
}
```

## Configuração via Arquivo .env

O SDK suporta configuração através de arquivo `.env`, facilitando o gerenciamento de credenciais:

### 1. Criar arquivo .env

Copie o arquivo `.env.example` e preencha com suas credenciais:

```bash
cp .env.example .env
```

Exemplo de arquivo `.env`:

```env
# Credenciais OAuth 2.0
INTER_PIX_CLIENT_ID=seu-client-id-aqui
INTER_PIX_CLIENT_SECRET=seu-client-secret-aqui

# Certificados
INTER_PIX_CERT_PATH=/caminho/para/certificado.crt
INTER_PIX_KEY_PATH=/caminho/para/chave.key

# Ambiente (sandbox ou production)
INTER_PIX_ENVIRONMENT=sandbox

# Configurações opcionais
INTER_PIX_HTTP_TIMEOUT=30s
INTER_PIX_MAX_RETRIES=3
INTER_PIX_MIN_RETRY_DELAY=1000ms
INTER_PIX_MAX_RETRY_DELAY=1500ms
```

### 2. Usar no código

```go
package main

import (
    "context"
    "log"

    interpix "github.com/pericles-luz/inter-pix"
    "github.com/pericles-luz/inter-pix/pix/cobranca"
)

func main() {
    // Carrega configuração do arquivo .env
    client, err := interpix.NewClientFromEnv()
    if err != nil {
        log.Fatal(err)
    }
    defer client.Close()

    // Usar o cliente normalmente
    ctx := context.Background()
    charge, err := client.Cobranca.CreateCharge(ctx, &cobranca.CreateChargeRequest{
        // ...
    })
}
```

### 3. Especificar arquivo .env customizado

```go
// Carregar de um arquivo diferente
client, err := interpix.NewClientFromEnv(".env.production")
```

## Opções de Configuração

O SDK oferece várias opções de configuração via padrão de functional options:

```go
client, err := interpix.NewClient(
    // Credenciais OAuth (obrigatório)
    interpix.WithCredentials(clientID, clientSecret),

    // Certificados mTLS (obrigatório)
    interpix.WithCertificate(certPath, keyPath),

    // Ambiente (padrão: Sandbox)
    interpix.WithEnvironment(interpix.Production),

    // Timeout HTTP (padrão: 30s)
    interpix.WithTimeout(60 * time.Second),

    // Número máximo de retries (padrão: 3)
    interpix.WithMaxRetries(5),

    // Intervalo de retry (padrão: 1000-1500ms)
    interpix.WithRetryDelay(500*time.Millisecond, 2000*time.Millisecond),

    // Logger customizado (opcional)
    interpix.WithLogger(myLogger),
)
```

## Tratamento de Erros

O SDK fornece erros detalhados com informações da API:

```go
charge, err := client.Cobranca.CreateCharge(ctx, req)
if err != nil {
    // Erro contém código HTTP, mensagem e código do erro da API
    log.Printf("Erro ao criar cobrança: %v", err)
    return
}
```

## Mecanismo de Retry

O SDK implementa retry automático com:
- **3 tentativas** por padrão
- **Intervalos aleatórios** entre 1000ms e 1500ms
- **Retry em erros 5xx** e erros de rede
- **Retry em 429** (rate limit)
- **Não faz retry em erros 4xx** (exceto 429)

## Exemplos

Veja o diretório [`examples/`](./examples/) para exemplos completos:

- [`examples/create_charge/`](./examples/create_charge/) - Criar e consultar cobranças Pix
- [`examples/env_config/`](./examples/env_config/) - Configuração via arquivo .env

### Executar exemplo

```bash
# Configurar variáveis de ambiente
export INTER_CLIENT_ID="seu-client-id"
export INTER_CLIENT_SECRET="seu-client-secret"
export INTER_CERT_PATH="/path/to/cert.pem"
export INTER_KEY_PATH="/path/to/key.pem"
export INTER_PIX_KEY="sua-chave-pix"

# Executar exemplo
cd examples/create_charge
go run main.go
```

## Desenvolvimento

### Compilar

```bash
/usr/local/go/bin/go build ./...
```

### Testes

```bash
# Testes unitários
/usr/local/go/bin/go test ./...

# Testes com cobertura
/usr/local/go/bin/go test -cover ./...

# Testes de integração (requer credenciais sandbox)
/usr/local/go/bin/go test -tags=integration ./integration/...
```

### Estrutura do Projeto

```
inter-pix/
├── client.go              # Cliente principal
├── config.go              # Configurações
├── errors.go              # Erros customizados
├── options.go             # Opções funcionais
├── internal/
│   ├── auth/             # OAuth 2.0 e cache de tokens
│   └── http/             # HTTP client com retry e mTLS
├── pix/
│   ├── cobranca/         # API Pix Cobrança
│   ├── pagamento/        # API Pix Pagamento
│   └── automatico/       # API Pix Automático
└── examples/             # Exemplos de uso
```

## Documentação da API

- [Documentação oficial da API Pix do Banco Inter](https://developers.inter.co/references/pix)
- [Portal de Desenvolvedores](https://developers.inter.co)

## Licença

MIT License - veja o arquivo [LICENSE](LICENSE) para detalhes.

## Contribuindo

Contribuições são bem-vindas! Por favor:

1. Faça um fork do projeto
2. Crie uma branch para sua feature (`git checkout -b feature/nova-feature`)
3. Commit suas mudanças (`git commit -am 'Adiciona nova feature'`)
4. Push para a branch (`git push origin feature/nova-feature`)
5. Abra um Pull Request

## Suporte

Para problemas relacionados ao SDK, abra uma issue no GitHub.

Para questões sobre a API do Banco Inter, consulte o [Portal de Desenvolvedores](https://developers.inter.co).
