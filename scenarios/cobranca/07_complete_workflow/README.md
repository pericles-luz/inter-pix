# Cenário: Fluxo Completo do Ciclo de Vida

**Categoria**: Workflow Completo
**Operações API**: CreateCharge + GetCharge + UpdateCharge + ListCharges + CancelCharge
**Complexidade**: Complexa

## Descrição

Este cenário demonstra o ciclo de vida completo de uma cobrança Pix, executando todas as operações principais em sequência: criar, consultar, atualizar, listar e cancelar. É o cenário mais abrangente e serve como documentação executável do fluxo completo.

## Pré-requisitos

1. Credenciais do Banco Inter sandbox configuradas em `.env`
2. Chave Pix ativa configurada no ambiente (`INTER_PIX_KEY`)

Ver [`../../SETUP.md`](../../SETUP.md) para instruções detalhadas.

## O Que Este Cenário Testa

- ✅ **CREATE**: Criação de cobrança
- ✅ **GET**: Consulta de detalhes
- ✅ **UPDATE**: Atualização de informações
- ✅ **LIST**: Listagem e busca
- ✅ **CANCEL**: Cancelamento
- ✅ Transições de estado
- ✅ Incremento de revisão
- ✅ Integração entre todas operações

## Fluxo do Cenário

```
┌─────────┐     ┌─────────┐     ┌─────────┐     ┌─────────┐     ┌─────────┐
│ CREATE  │────▶│   GET   │────▶│ UPDATE  │────▶│  LIST   │────▶│ CANCEL  │
└─────────┘     └─────────┘     └─────────┘     └─────────┘     └─────────┘
   │                │                │                │                │
   ▼                ▼                ▼                ▼                ▼
 ATIVA           ATIVA           ATIVA            ATIVA         REMOVIDA
Revisão: 0     Revisão: 0      Revisão: 1      Revisão: 1     Revisão: 1
```

## Comportamento Esperado

### Exemplo de Saída

```
=====================================
Cenário: 07_complete_workflow
Descrição: Fluxo completo do ciclo de vida de uma cobrança
Categoria: Workflow Completo
=====================================

Este cenário demonstra o ciclo de vida completo:
  CREATE → GET → UPDATE → LIST → CANCEL

Step 1: CREATE - Criar cobrança inicial...
✓ CREATE bem-sucedido
  TxID: abc123def456...
  Status: ATIVA
  Revisão: 0

Step 2: GET - Consultar a cobrança...
✓ GET bem-sucedido
  TxID: abc123def456...
  Status: ATIVA
  Valor: R$ 75.00
  Devedor: Cliente Workflow Completo

Step 3: UPDATE - Atualizar dados do devedor...
✓ UPDATE bem-sucedido
  Revisão atualizada: 0 → 1
  Nome atualizado: Cliente Workflow Completo → Cliente Workflow Atualizado

Step 4: LIST - Buscar a cobrança na listagem...
✓ LIST bem-sucedido
  Total de cobranças ativas: 5
  ✓ Nossa cobrança encontrada na lista

Step 5: CANCEL - Cancelar a cobrança...
✓ CANCEL bem-sucedido

Step 6: Verificação final do status...
✓ Verificação concluída
  Status final: REMOVIDA_PELO_USUARIO_RECEBEDOR

════════════════════════════════════
RESUMO DO CICLO DE VIDA
════════════════════════════════════

TxID: abc123def456...

Evolução do Status:
  1. CREATE:  ATIVA
  2. GET:     ATIVA
  3. UPDATE:  ATIVA
  4. CANCEL:  (operação executada)
  5. FINAL:   REMOVIDA_PELO_USUARIO_RECEBEDOR

Evolução da Revisão:
  CREATE:  0
  UPDATE:  1
  FINAL:   1

Operações Executadas:
  ✓ CreateCharge  - Criou cobrança
  ✓ GetCharge     - Consultou detalhes
  ✓ UpdateCharge  - Atualizou dados
  ✓ ListCharges   - Listou cobranças
  ✓ CancelCharge  - Cancelou cobrança

✓ Workflow completo executado com sucesso!

=====================================
Cenário concluído!
=====================================
```

## Executando Este Cenário

```bash
cd scenarios/cobranca/07_complete_workflow
go run main.go
```

## Detalhamento do Fluxo

### Step 1: CREATE

- Cria cobrança com dados iniciais
- Valor: R$ 75.00
- Devedor: Cliente Workflow Completo
- Resultado: TxID gerado, Status ATIVA, Revisão 0

### Step 2: GET

- Consulta cobrança pelo TxID
- Valida todos os campos retornados
- Confirma que dados batem com a criação

### Step 3: UPDATE

- Atualiza nome do devedor e mensagem
- Incrementa revisão (0 → 1)
- Status permanece ATIVA

### Step 4: LIST

- Lista cobranças ativas da última hora
- Procura nossa cobrança na lista
- Valida que aparece nos resultados

### Step 5: CANCEL

- Cancela a cobrança
- Status muda para REMOVIDA_PELO_USUARIO_RECEBEDOR
- Revisão permanece em 1

### Step 6: Verificação Final

- Consulta estado final via GetCharge
- Confirma cancelamento
- Exibe resumo completo

## Aprendizados Deste Cenário

### 1. Sequência de Operações

Demonstra ordem típica de operações em uma aplicação real:
1. Criar quando usuário inicia pagamento
2. Consultar para exibir status
3. Atualizar se dados mudarem
4. Listar para dashboard/relatórios
5. Cancelar se necessário

### 2. Gerenciamento de Estado

- Status evolui conforme operações
- Revisão rastreia atualizações
- Cada operação preserva TxID

### 3. Integração de APIs

Todas as operações funcionam juntas de forma coesa:
- TxID do CREATE é usado em todas outras
- GET confirma UPDATE
- LIST encontra cobrança criada
- CANCEL altera estado verificável via GET

## Casos de Uso Reais

### E-commerce Completo

```go
// 1. Cliente inicia checkout
charge, _ := client.Cobranca.CreateCharge(ctx, cartToChargeRequest(cart))

// 2. Exibe QR Code e aguarda pagamento
displayQRCode(charge.PixCopiaECola)

// 3. Cliente atualiza dados
if addressChanged {
    client.Cobranca.UpdateCharge(ctx, charge.TxID, newAddress)
}

// 4. Polling para verificar pagamento
for !paid {
    charge, _ = client.Cobranca.GetCharge(ctx, charge.TxID)
    if charge.Status == "CONCLUIDA" {
        paid = true
    }
    time.Sleep(5 * time.Second)
}

// 5. Se timeout, cancela
if timeout {
    client.Cobranca.CancelCharge(ctx, charge.TxID)
}
```

### Dashboard de Cobranças

```go
// Lista todas cobranças do mês
charges := getAllChargesMonth()

// Para cada cobrança, pega detalhes
for _, charge := range charges {
    details, _ := client.Cobranca.GetCharge(ctx, charge.TxID)
    displayInDashboard(details)
}

// Permite cancelamento em lote
if bulkCancel {
    for _, txID := range selectedTxIDs {
        client.Cobranca.CancelCharge(ctx, txID)
    }
}
```

## Possíveis Erros

| Passo | Erro | Causa | Solução |
|-------|------|-------|---------|
| CREATE | Chave inválida | INTER_PIX_KEY incorreta | Verificar .env |
| GET | 404 | TxID não existe | Verificar CREATE |
| UPDATE | Não pode atualizar | Status não é ATIVA | Verificar status |
| LIST | Período inválido | Datas incorretas | Ajustar filtros |
| CANCEL | Já cancelada | Executou duas vezes | Verificar lógica |

## Referência da API

- [Criar Cobrança](https://developers.inter.co/references/pix#tag/Cobranca-Imediata/operation/PixCreateCharge)
- [Consultar Cobrança](https://developers.inter.co/references/pix#tag/Cobranca-Imediata/operation/PixGetCharge)
- [Atualizar Cobrança](https://developers.inter.co/references/pix#tag/Cobranca-Imediata/operation/PixUpdateCharge)
- [Listar Cobranças](https://developers.inter.co/references/pix#tag/Cobranca-Imediata/operation/PixListCharges)
- [Cancelar Cobrança](https://developers.inter.co/references/pix#tag/Cobranca-Imediata/operation/PixCancelCharge)

## Cenários Relacionados

Este cenário combina todos os anteriores:
- [`01_create_simple`](../01_create_simple/) - CREATE
- [`03_get_charge`](../03_get_charge/) - GET
- [`04_list_charges_pagination`](../04_list_charges_pagination/) - LIST
- [`05_update_charge`](../05_update_charge/) - UPDATE
- [`06_cancel_charge`](../06_cancel_charge/) - CANCEL

## Próximos Passos

1. ✅ Use este cenário como base para sua aplicação
2. ✅ Adapte o fluxo conforme suas necessidades
3. ✅ Implemente webhooks para notificações assíncronas
4. ✅ Adicione tratamento de erros robusto
5. ✅ Explore cenários avançados como [`10_with_additional_info`](../10_with_additional_info/)

## Extensões Possíveis

### Adicionar Webhook

```go
// Antes de aguardar pagamento, configure webhook
webhookURL := "https://seu-app.com/webhook/pix"
// Configure no portal do Inter
```

### Adicionar Retry Logic

```go
// Retry em operações críticas
func createChargeWithRetry(req *CreateChargeRequest) (*Charge, error) {
    for i := 0; i < 3; i++ {
        charge, err := client.Cobranca.CreateCharge(ctx, req)
        if err == nil {
            return charge, nil
        }
        time.Sleep(time.Second * time.Duration(i+1))
    }
    return nil, errors.New("falha após 3 tentativas")
}
```

### Adicionar Logging

```go
// Log cada operação
log.Printf("[CREATE] TxID: %s, Valor: %s", charge.TxID, charge.Valor.Original)
log.Printf("[UPDATE] TxID: %s, Revisão: %d", charge.TxID, charge.Revisao)
log.Printf("[CANCEL] TxID: %s, Status: %s", charge.TxID, charge.Status)
```

## Notas Técnicas

### Performance

- Workflow completo: ~2-5 segundos
- Cada operação: ~500ms em média
- Use context com timeout apropriado

### Idempotência

- CREATE com TxID customizado é idempotente
- UPDATE pode ser executado múltiplas vezes
- CANCEL é idempotente (cancelar cancelado não dá erro)

### Concorrência

Cuidado com race conditions:
- Não UPDATE e CANCEL simultaneamente
- Use locks se múltiplas goroutines acessarem mesma cobrança
- Webhook pode chegar durante UPDATE

## Troubleshooting

### "Cobrança não apareceu no LIST"

**Causa**: Pode estar em página diferente ou filtro incorreto.

**Solução**: Ajuste período de busca ou remova filtro de status.

### "UPDATE falhou após CANCEL"

**Causa**: Cobrança cancelada não pode ser atualizada.

**Solução**: Ordem correta é UPDATE antes de CANCEL.

### Workflow muito lento

**Causa**: Múltiplas requisições síncronas.

**Solução**: Considere operações assíncronas ou cache onde apropriado.
