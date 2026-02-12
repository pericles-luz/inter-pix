# Cenário: Criar Cobrança com TxID Customizado

**Categoria**: Edge Case
**Operações API**: CreateCharge (POST e PUT)
**Complexidade**: Moderada

## Descrição

Este cenário demonstra a diferença entre POST (TxID gerado automaticamente) e PUT (TxID customizado fornecido). O uso de TxID customizado é essencial para idempotência e rastreamento com IDs próprios.

## Pré-requisitos

1. Credenciais do Banco Inter sandbox configuradas em `.env`
2. Chave Pix ativa (`INTER_PIX_KEY`)

Ver [`../../SETUP.md`](../../SETUP.md) para instruções detalhadas.

## O Que Este Cenário Testa

- ✅ POST sem TxID (gerado automaticamente)
- ✅ PUT com TxID customizado
- ✅ Preservação do TxID customizado
- ✅ Idempotência (tentativa de duplicação)
- ✅ Comparação entre ambas abordagens

## POST vs PUT

### POST (sem TxID)

```go
req := &cobranca.CreateChargeRequest{
    // TxID não é fornecido
    Valor: cobranca.Valor{Original: "20.00"},
    // ... outros campos
}

charge, _ := client.Cobranca.CreateCharge(ctx, req)
// TxID é gerado pela API
```

**Características**:
- TxID gerado automaticamente (32 chars)
- Mais simples
- Sem garantia de idempotência
- Cada chamada cria nova cobrança

### PUT (com TxID)

```go
customTxID := "CUSTOM00000000000000000000000001"

req := &cobranca.CreateChargeRequest{
    TxID: customTxID,  // TxID fornecido
    Valor: cobranca.Valor{Original: "30.00"},
    // ... outros campos
}

charge, _ := client.Cobranca.CreateCharge(ctx, req)
// TxID customizado é preservado
```

**Características**:
- TxID definido pela aplicação
- Controle total sobre identificador
- Idempotência garantida
- Tentativa de duplicação retorna erro

## Formato do TxID Customizado

### Regras

- **Comprimento**: Exatamente 32 caracteres
- **Caracteres**: Alfanuméricos (a-z, A-Z, 0-9)
- **Unicidade**: Deve ser único na sua conta
- **Case-sensitive**: `ABC` ≠ `abc`

### Exemplos Válidos

```go
"CUSTOM00000000000000000000000001"  // Prefixo + números
"ORDER12345TIMESTAMP00000000000"   // Order ID + timestamp
"a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6"  // Hash MD5
```

### Exemplos Inválidos

```go
"ABC"                    // Muito curto (< 32)
"ABC123-DEF456"          // Caractere inválido (-)
"ABC@123"                // Caractere inválido (@)
"TOO_LONG_TXID_HERE..."  // Muito longo (> 32)
```

## Quando Usar PUT (TxID Customizado)

### ✅ Use PUT Quando

1. **Idempotência é crítica**
   ```go
   // Retry seguro - não cria duplicatas
   for i := 0; i < 3; i++ {
       _, err := client.Cobranca.CreateCharge(ctx, req)
       if err == nil {
           break
       }
   }
   ```

2. **Rastreamento com IDs próprios**
   ```go
   txID := fmt.Sprintf("ORDER%028d", orderID)
   req.TxID = txID
   ```

3. **Integração com sistemas legados**
   ```go
   // Usa ID do sistema antigo
   txID := padTo32Chars(legacySystemID)
   ```

4. **Retry após timeout**
   ```go
   // Se timeout, pode retentar com mesmo TxID
   ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
   defer cancel()

   _, err := client.Cobranca.CreateCharge(ctx, req)
   if err == context.DeadlineExceeded {
       // Retry com mesmo TxID é seguro
       _, err = client.Cobranca.CreateCharge(ctx, req)
   }
   ```

### ❌ Não Use PUT Quando

- Não precisa de idempotência
- Não tem requisitos especiais de ID
- Quer simplicidade (use POST)

## Gerando TxID Customizado

### Exemplo 1: Com Timestamp

```go
func generateTxID() string {
    timestamp := time.Now().UnixNano()
    return fmt.Sprintf("TX%030d", timestamp)
}
```

### Exemplo 2: Com UUID

```go
import "github.com/google/uuid"

func generateTxID() string {
    u := uuid.New()
    return strings.ReplaceAll(u.String(), "-", "")[:32]
}
```

### Exemplo 3: Com Order ID

```go
func orderToTxID(orderID int) string {
    return fmt.Sprintf("ORDER%027d", orderID)
}
```

## Idempotência

### Comportamento com POST

```go
// Chamada 1
charge1, _ := client.Cobranca.CreateCharge(ctx, req)
// TxID: abc123...

// Chamada 2 (mesma req)
charge2, _ := client.Cobranca.CreateCharge(ctx, req)
// TxID: def456... (DIFERENTE - criou nova cobrança)
```

### Comportamento com PUT

```go
req.TxID = "CUSTOM00000000000000000000000001"

// Chamada 1
charge1, _ := client.Cobranca.CreateCharge(ctx, req)
// TxID: CUSTOM00000000000000000000000001

// Chamada 2 (mesmo TxID)
charge2, err := client.Cobranca.CreateCharge(ctx, req)
// ERRO: TxID já existe
```

## Exemplo de Saída

```
Cenário 1: POST sem TxID (comportamento padrão)
────────────────────────────────────────────────
✓ POST bem-sucedido
  TxID gerado: a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6
  Comprimento: 32 caracteres
  Status: ATIVA

Cenário 2: PUT com TxID customizado
────────────────────────────────────────────────
TxID customizado gerado: CUSTOM00000000000000000000000001
Comprimento: 32 caracteres

✓ PUT bem-sucedido
  TxID usado: CUSTOM00000000000000000000000001
  Status: ATIVA

✓ TxID customizado foi preservado corretamente

Cenário 3: Idempotência - Reenviar mesmo TxID
────────────────────────────────────────────────
Tentando criar cobrança com TxID já existente...
⚠ Erro esperado: TxID já existe

✓ Comportamento correto: TxID duplicado não é permitido

COMPARAÇÃO POST vs PUT
POST (sem TxID):
  Controle: API gerencia
  Idempotência: Não garantida

PUT (com TxID):
  Controle: Aplicação gerencia
  Idempotência: Garantida
```

## Executando Este Cenário

```bash
cd scenarios/cobranca/02_create_with_txid
go run main.go
```

## Possíveis Erros

| Erro | Causa | Solução |
|------|-------|---------|
| `TxID já existe` | TxID duplicado | Gerar novo TxID único |
| `TxID inválido` | Formato incorreto | Validar 32 chars alfanuméricos |
| `TxID muito curto/longo` | Comprimento ≠ 32 | Ajustar para 32 caracteres exatos |

## Referência da API

- [Documentação - Criar Cobrança (POST)](https://developers.inter.co/references/pix#tag/Cobranca-Imediata/operation/PixCreateCharge)
- [Documentação - Criar Cobrança (PUT)](https://developers.inter.co/references/pix#tag/Cobranca-Imediata/operation/PixPutCharge)

## Cenários Relacionados

- [`01_create_simple`](../01_create_simple/) - POST básico
- [`07_complete_workflow`](../07_complete_workflow/) - Fluxo completo
- [`08_error_invalid_data`](../08_error_invalid_data/) - Erros de validação

## Próximos Passos

1. ✅ Decida se precisa de TxID customizado
2. ✅ Implemente geração de TxID se necessário
3. ✅ Use PUT para idempotência crítica
4. ✅ Use POST para casos simples
