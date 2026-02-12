# Cenário: Consultar Cobrança Pix

**Categoria**: Happy Path
**Operações API**: CreateCharge (POST) + GetCharge (GET)
**Complexidade**: Simples

## Descrição

Este cenário demonstra como consultar uma cobrança Pix existente usando o TxID. A operação GetCharge é essencial para verificar o status de uma cobrança, obter detalhes completos ou validar se um pagamento foi efetuado.

## Pré-requisitos

1. Credenciais do Banco Inter sandbox configuradas em `.env`
2. Chave Pix ativa configurada no ambiente (`INTER_PIX_KEY`)
3. Acesso à API sandbox do Inter

Ver [`../../SETUP.md`](../../SETUP.md) para instruções detalhadas de configuração.

## O Que Este Cenário Testa

- ✅ Criação de cobrança para teste
- ✅ Consulta de cobrança por TxID via GetCharge
- ✅ Retorno de todos os campos da cobrança
- ✅ Verificação de status atual
- ✅ Acesso a dados do devedor
- ✅ Recuperação de Pix Copia e Cola

## Comportamento Esperado

### Execução Bem-Sucedida

Quando executado com sucesso, este cenário deve:

1. **Criar uma cobrança** para ter um TxID válido
2. **Consultar a cobrança** usando GetCharge
3. **Exibir detalhes completos**:
   - TxID e status
   - Data de criação e expiração
   - Dados do devedor
   - Valor da cobrança
   - Chave Pix
   - Pix Copia e Cola
   - Location (URL)
   - Número de revisão

### Exemplo de Saída

```
=====================================
Cenário: 03_get_charge
Descrição: Consultar uma cobrança Pix por TxID
Categoria: Happy Path
=====================================

Passo 1: Criar uma cobrança para consultar...
✓ Cobrança criada
  TxID: abc123def456ghi789jkl012mno345pq

Passo 2: Consultar a cobrança por TxID...
✓ Cobrança consultada com sucesso

Detalhes da Cobrança:
─────────────────────────────────────
  TxID: abc123def456ghi789jkl012mno345pq
  Status: ATIVA
  Revisão: 0

Calendário:
  Criação: 2024-01-15T10:30:00.000Z
  Expira em: 3600 segundos

Devedor:
  CPF: 12345678909
  Nome: Usuario Teste GetCharge

Valor:
  Original: R$ 25.00

Chave Pix:
  12345678909

Solicitação ao Pagador:
  Pagamento de teste - Cenario 03

Pix Copia e Cola:
  00020126580014br.gov.bcb.pix0136abc123def456ghi789jkl012m...

Location:
  https://pix.example.com/qr/v2/abc123...

✓ Cenário executado com sucesso!

Observações:
  • GetCharge retorna todos os detalhes da cobrança
  • Pode ser usado para verificar status de pagamento
  • Revisão indica número de atualizações (0 = original)
  • Todos os campos da criação estão disponíveis

=====================================
Cenário concluído!
=====================================
```

## Possíveis Erros

| Erro | Causa | Solução |
|------|-------|---------|
| `Erro ao criar cliente` | Arquivo `.env` faltando | Ver [`../../SETUP.md`](../../SETUP.md) |
| `Erro ao criar cobrança` | Problema na criação inicial | Verificar campos obrigatórios e chave Pix |
| `Erro ao consultar cobrança` | TxID inválido ou não encontrado | Usar TxID válido de cobrança existente |
| `404 Not Found` | Cobrança não existe | Verificar se TxID está correto |

## Executando Este Cenário

### Do Diretório do Cenário

```bash
cd scenarios/cobranca/03_get_charge
go run main.go
```

### Do Diretório Raiz do Projeto

```bash
cd scenarios/cobranca/03_get_charge && go run main.go
```

## Uso da API GetCharge

### Método

```go
charge, err := client.Cobranca.GetCharge(ctx, txID)
```

### Parâmetros

| Parâmetro | Tipo | Descrição |
|-----------|------|-----------|
| `ctx` | context.Context | Contexto da requisição |
| `txID` | string | Identificador único da cobrança (32 caracteres) |

### Retorno

Retorna uma struct `Charge` com todos os campos:

```go
type Charge struct {
    TxID               string
    Status             string
    Revisao            int
    Calendario         Calendario
    Devedor            *Devedor
    Valor              Valor
    Chave              string
    SolicitacaoPagador string
    PixCopiaECola      string
    Location           string
    InfoAdicionais     []InfoAdicional
}
```

## Campos Retornados

### Campos Principais

| Campo | Tipo | Descrição |
|-------|------|-----------|
| `TxID` | string | Identificador único (32 chars) |
| `Status` | string | ATIVA, CONCLUIDA, REMOVIDA_* |
| `Revisao` | int | Número de atualizações (0 = original) |

### Calendario

| Campo | Tipo | Descrição |
|-------|------|-----------|
| `Criacao` | string | Data/hora de criação (ISO 8601) |
| `Expiracao` | int | Tempo de vida em segundos |

### Devedor

| Campo | Tipo | Descrição |
|-------|------|-----------|
| `CPF` | string | CPF do devedor (11 dígitos) |
| `CNPJ` | string | CNPJ do devedor (14 dígitos) |
| `Nome` | string | Nome do devedor |

### Valor

| Campo | Tipo | Descrição |
|-------|------|-----------|
| `Original` | string | Valor em reais (formato decimal) |

## Casos de Uso Práticos

### 1. Verificar Status de Pagamento

```go
charge, err := client.Cobranca.GetCharge(ctx, txID)
if err != nil {
    // Trata erro
}

if charge.Status == "CONCLUIDA" {
    fmt.Println("Cobrança foi paga!")
} else {
    fmt.Println("Aguardando pagamento...")
}
```

### 2. Polling para Atualização

```go
for {
    charge, _ := client.Cobranca.GetCharge(ctx, txID)

    if charge.Status == "CONCLUIDA" {
        break
    }

    time.Sleep(5 * time.Second) // Aguarda 5 segundos
}
```

### 3. Exibir QR Code Novamente

```go
charge, _ := client.Cobranca.GetCharge(ctx, txID)
fmt.Println("Pix Copia e Cola:", charge.PixCopiaECola)
// Gerar QR code a partir do PixCopiaECola
```

## Status Possíveis

| Status | Significado |
|--------|-------------|
| `ATIVA` | Cobrança aguardando pagamento |
| `CONCLUIDA` | Cobrança paga com sucesso |
| `REMOVIDA_PELO_USUARIO_RECEBEDOR` | Cancelada pelo recebedor |
| `REMOVIDA_PELO_PSP` | Removida pelo sistema (expirou ou erro) |

## Referência da API

- [Documentação Oficial - Consultar Cobrança Imediata](https://developers.inter.co/references/pix#tag/Cobranca-Imediata/operation/PixGetCharge)
- [Guia de Status de Cobrança](https://developers.inter.co/docs/pix#status-de-cobranca)

## Cenários Relacionados

- [`01_create_simple`](../01_create_simple/) - Criar cobrança básica
- [`04_list_charges_pagination`](../04_list_charges_pagination/) - Listar múltiplas cobranças
- [`05_update_charge`](../05_update_charge/) - Atualizar cobrança existente
- [`09_error_not_found`](../09_error_not_found/) - Tratar erro 404 ao consultar

## Próximos Passos

Após executar este cenário:

1. ✅ Use o TxID para testar [`05_update_charge`](../05_update_charge/)
2. ✅ Teste [`06_cancel_charge`](../06_cancel_charge/) para cancelar
3. ✅ Veja [`07_complete_workflow`](../07_complete_workflow/) para fluxo completo
4. ✅ Explore [`09_error_not_found`](../09_error_not_found/) para casos de erro

## Notas Técnicas

### Campo Revisao

O campo `Revisao` indica quantas vezes a cobrança foi atualizada:
- `0` - Cobrança original, sem atualizações
- `1` - Primeira atualização (via UpdateCharge)
- `2+` - Múltiplas atualizações

### Performance

- GetCharge é uma operação leve e rápida
- Seguro usar em polling (com intervalo adequado)
- Recomendado: intervalo mínimo de 5 segundos entre consultas

### Expiração

Após expirar, a cobrança:
- Muda status para `REMOVIDA_PELO_PSP`
- Não pode mais ser paga
- Ainda pode ser consultada por um período
- Eventualmente é removida do sistema

## Troubleshooting

### Erro: "Cobrança não encontrada"

**Causa**: TxID não existe ou cobrança foi removida.

**Solução**:
1. Verifique se o TxID está correto (32 caracteres)
2. Confirme que a cobrança não expirou há muito tempo
3. Use ListCharges para verificar cobranças disponíveis

### Campo PixCopiaECola vazio

**Causa**: Cobrança foi cancelada ou expirou.

**Solução**:
1. Verifique o status da cobrança
2. Se REMOVIDA_*, crie uma nova cobrança
3. PixCopiaECola só está disponível para status ATIVA

### Dados Diferentes da Criação

**Causa**: Cobrança foi atualizada (UpdateCharge).

**Solução**:
1. Verifique o campo `Revisao` (se > 0, foi atualizada)
2. Isso é comportamento esperado
3. GetCharge sempre retorna estado mais recente
