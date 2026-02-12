# Cenário: Cancelar Cobrança

**Categoria**: Happy Path
**Operações API**: CreateCharge (POST) + CancelCharge (DELETE) + GetCharge (GET)
**Complexidade**: Simples

## Descrição

Este cenário demonstra como cancelar uma cobrança Pix ativa. O cancelamento é irreversível e impede que a cobrança receba pagamento, útil quando um cliente desiste da compra ou quando há erro no valor/dados.

## Pré-requisitos

1. Credenciais do Banco Inter sandbox configuradas em `.env`
2. Chave Pix ativa configurada no ambiente (`INTER_PIX_KEY`)

Ver [`../../SETUP.md`](../../SETUP.md) para instruções detalhadas.

## O Que Este Cenário Testa

- ✅ Criação de cobrança ativa
- ✅ Cancelamento via CancelCharge
- ✅ Mudança de status para REMOVIDA_PELO_USUARIO_RECEBEDOR
- ✅ Verificação pós-cancelamento
- ✅ Irreversibilidade do cancelamento

## Comportamento Esperado

1. **Criar cobrança** ATIVA
2. **Cancelar** via CancelCharge
3. **Verificar mudança** de status
4. **Confirmar** que não pode mais ser paga

### Exemplo de Saída

```
=====================================
Cenário: 06_cancel_charge
Descrição: Cancelar uma cobrança Pix ativa
Categoria: Happy Path
=====================================

Passo 1: Criar uma cobrança para cancelar...
✓ Cobrança criada
  TxID: abc123...
  Status inicial: ATIVA
  Valor: R$ 15.00

Passo 2: Cancelar a cobrança...
✓ Cobrança cancelada com sucesso

Passo 3: Verificar status após cancelamento...
✓ Cobrança consultada

Comparação de status:
  Status antes:  ATIVA
  Status depois: REMOVIDA_PELO_USUARIO_RECEBEDOR

✓ Status mudou corretamente

Consequências do cancelamento:
  • Cobrança não pode mais receber pagamento
  • Pix Copia e Cola torna-se inválido
  • QR Code não funciona mais
  • Permanece consultável via GetCharge

✓ Cenário executado com sucesso!
=====================================
```

## Executando Este Cenário

```bash
cd scenarios/cobranca/06_cancel_charge
go run main.go
```

## Uso da API

### Método

```go
err := client.Cobranca.CancelCharge(ctx, txID)
```

### Parâmetros

| Parâmetro | Tipo | Descrição |
|-----------|------|-----------|
| `ctx` | context.Context | Contexto da requisição |
| `txID` | string | TxID da cobrança a cancelar |

### Retorno

Retorna apenas erro ou nil. Não retorna objeto Charge.

## Mudança de Status

```
ATIVA → REMOVIDA_PELO_USUARIO_RECEBEDOR
```

Este status indica que o recebedor (você) cancelou a cobrança intencionalmente.

### Diferença entre Status de Remoção

| Status | Quem Removeu | Quando Ocorre |
|--------|--------------|---------------|
| `REMOVIDA_PELO_USUARIO_RECEBEDOR` | Recebedor | Cancelamento manual via API |
| `REMOVIDA_PELO_PSP` | Sistema | Expiração automática ou erro |

## Consequências do Cancelamento

### ✅ O Que Continua Funcionando

- GetCharge (consulta)
- ListCharges (aparece na listagem)
- Dados permanecem acessíveis

### ❌ O Que Para de Funcionar

- Pagamento via Pix Copia e Cola
- Escaneamento do QR Code
- UpdateCharge (não pode atualizar)
- Reativação (não é possível)

## Quando Cancelar

### ✅ Casos de Uso Válidos

1. **Cliente desistiu** da compra
2. **Valor incorreto** (criar nova cobrança)
3. **Dados errados** do devedor
4. **Duplicação** (cancelar duplicata)
5. **Timeout** do carrinho de compras
6. **Estorno** preventivo

### ❌ Não Cancelar Se

1. Pagamento já foi efetuado (status CONCLUIDA)
2. Cobrança já expirou (remover não faz diferença)
3. Apenas para teste (deixe expirar naturalmente)

## Restrições

- **Apenas ATIVAS** podem ser canceladas
- **Cancelamento é irreversível**
- **Não gera estorno** (use API de estorno para pagamentos já efetuados)

## Uso Prático

### Exemplo 1: Cancelar por Timeout

```go
// Carrinho expirou, cancelar cobrança
func cancelExpiredCart(cartID string, txID string) error {
    err := client.Cobranca.CancelCharge(ctx, txID)
    if err != nil {
        log.Printf("Erro ao cancelar cobrança %s: %v", txID, err)
        return err
    }

    log.Printf("Carrinho %s: cobrança cancelada", cartID)
    return nil
}
```

### Exemplo 2: Cancelamento com Validação

```go
func safeCancelCharge(txID string) error {
    // Verifica status atual
    charge, err := client.Cobranca.GetCharge(ctx, txID)
    if err != nil {
        return fmt.Errorf("erro ao consultar: %w", err)
    }

    // Só cancela se ATIVA
    if charge.Status != "ATIVA" {
        return fmt.Errorf("cobrança não está ativa (status: %s)", charge.Status)
    }

    // Cancela
    if err := client.Cobranca.CancelCharge(ctx, txID); err != nil {
        return fmt.Errorf("erro ao cancelar: %w", err)
    }

    return nil
}
```

### Exemplo 3: Cancelamento em Lote

```go
func cancelMultipleCharges(txIDs []string) (cancelled int, failed int) {
    for _, txID := range txIDs {
        err := client.Cobranca.CancelCharge(ctx, txID)
        if err != nil {
            log.Printf("Falha ao cancelar %s: %v", txID, err)
            failed++
            continue
        }

        cancelled++
    }

    return cancelled, failed
}
```

## Possíveis Erros

| Erro | Causa | Solução |
|------|-------|---------|
| `404 Not Found` | TxID não existe | Verificar TxID |
| `Cobrança não pode ser cancelada` | Status diferente de ATIVA | Verificar status atual |
| `Cobrança já cancelada` | Já foi cancelada antes | Verificar via GetCharge |
| `Permissão negada` | Cobrança de outra conta | Usar credenciais corretas |

## Referência da API

- [Documentação Oficial - Cancelar Cobrança](https://developers.inter.co/references/pix#tag/Cobranca-Imediata/operation/PixCancelCharge)

## Cenários Relacionados

- [`01_create_simple`](../01_create_simple/) - Criar cobrança
- [`03_get_charge`](../03_get_charge/) - Verificar status
- [`05_update_charge`](../05_update_charge/) - Atualizar antes de cancelar
- [`07_complete_workflow`](../07_complete_workflow/) - Fluxo completo

## Próximos Passos

1. ✅ Implemente lógica de cancelamento em timeouts
2. ✅ Use em fluxo de carrinho de compras
3. ✅ Teste [`07_complete_workflow`](../07_complete_workflow/) para visão completa
4. ✅ Configure webhooks para notificações de pagamento

## Notas Técnicas

### Performance

- Operação rápida (< 1 segundo)
- Não há delay ou processamento assíncrono
- Mudança de status é imediata

### Auditoria

- Cancelamentos ficam registrados no histórico
- Use ListCharges com filtro para auditar cancelamentos
- Campo Revisao não muda (cancelamento não é update)

### Webhook

Se configurado, webhook é disparado com:
- Evento: `cobranca.removida`
- Tipo: `REMOVIDA_PELO_USUARIO_RECEBEDOR`
- TxID da cobrança cancelada

## Troubleshooting

### Erro: "Cobrança não pode ser cancelada"

**Causa**: Status não é ATIVA.

**Solução**:
```go
charge, _ := client.Cobranca.GetCharge(ctx, txID)
fmt.Println("Status atual:", charge.Status)
```

### Cancelamento Não Reflete

**Causa**: Cache ou delay (raro).

**Solução**:
1. Aguarde alguns segundos
2. Faça GetCharge novamente
3. Verifique logs da API

### Erro 404 ao Cancelar

**Causa**: Cobrança não existe ou já foi removida pelo sistema.

**Solução**:
1. Verifique TxID
2. Confirme que cobrança não expirou
3. Use ListCharges para verificar existência
