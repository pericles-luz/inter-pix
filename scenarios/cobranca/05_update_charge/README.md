# Cenário: Atualizar Cobrança

**Categoria**: Happy Path
**Operações API**: CreateCharge (POST) + UpdateCharge (PATCH) + GetCharge (GET)
**Complexidade**: Moderada

## Descrição

Este cenário demonstra como atualizar informações de uma cobrança Pix existente. A operação UpdateCharge permite modificar dados do devedor e mensagem ao pagador, útil para corrigir informações ou adicionar detalhes.

## Pré-requisitos

1. Credenciais do Banco Inter sandbox configuradas em `.env`
2. Chave Pix ativa configurada no ambiente (`INTER_PIX_KEY`)

Ver [`../../SETUP.md`](../../SETUP.md) para instruções detalhadas.

## O Que Este Cenário Testa

- ✅ Criação de cobrança inicial
- ✅ Atualização de dados do devedor
- ✅ Modificação de mensagem ao pagador
- ✅ Incremento do número de revisão
- ✅ Verificação das mudanças aplicadas
- ✅ Preservação de campos não modificáveis

## Comportamento Esperado

1. **Criar cobrança** com dados iniciais
2. **Atualizar campos** permitidos (devedor, mensagem)
3. **Verificar incremento** de revisão
4. **Confirmar mudanças** via GetCharge

### Exemplo de Saída

```
=====================================
Cenário: 05_update_charge
Descrição: Atualizar informações de uma cobrança
Categoria: Happy Path
=====================================

Passo 1: Criar uma cobrança para atualizar...
✓ Cobrança criada
  TxID: abc123...
  Status: ATIVA
  Revisão: 0

Estado inicial:
  Devedor: Usuario Original (CPF: 12345678909)
  Valor: R$ 50.00
  Mensagem: Mensagem original

Passo 2: Atualizar informações da cobrança...
✓ Cobrança atualizada com sucesso
  TxID: abc123... (mantido)
  Status: ATIVA (mantido)
  Revisão: 1 (incrementado)

Estado após atualização:
  Devedor: Usuario Atualizado (CPF: 98765432100)
  Valor: R$ 50.00 (mantido)
  Mensagem: Mensagem atualizada - Novo texto

Comparação:
  Nome devedor:    Original → Atualizado
  CPF devedor:     123... → 987...
  Revisão:         0 → 1

✓ Cenário executado com sucesso!
=====================================
```

## Executando Este Cenário

```bash
cd scenarios/cobranca/05_update_charge
go run main.go
```

## Campos Atualizáveis

### ✅ Podem ser Atualizados

| Campo | Tipo | Descrição |
|-------|------|-----------|
| `Devedor.CPF` | string | CPF do devedor |
| `Devedor.CNPJ` | string | CNPJ do devedor |
| `Devedor.Nome` | string | Nome do devedor |
| `SolicitacaoPagador` | string | Mensagem para o pagador |

### ❌ NÃO Podem ser Atualizados

- `TxID` - Identificador único (imutável)
- `Valor` - Valor da cobrança (fixo após criação)
- `Chave` - Chave Pix (imutável)
- `Calendario.Expiracao` - Tempo de expiração (fixo)
- `Status` - Controlado pelo sistema

## Restrições

1. **Apenas cobranças ATIVAS** podem ser atualizadas
2. **Cobranças pagas** (CONCLUIDA) não podem ser modificadas
3. **Cobranças canceladas** (REMOVIDA_*) não podem ser atualizadas
4. **Valor não pode ser alterado** após criação

## Uso Prático

### Exemplo 1: Corrigir Nome do Devedor

```go
updateReq := &cobranca.UpdateChargeRequest{
    Devedor: &cobranca.Devedor{
        CPF:  "12345678909", // Mantém CPF
        Nome: "Nome Corrigido",
    },
}

updated, err := client.Cobranca.UpdateCharge(ctx, txID, updateReq)
```

### Exemplo 2: Adicionar Mensagem Detalhada

```go
updateReq := &cobranca.UpdateChargeRequest{
    SolicitacaoPagador: "Pedido #12345 - Produto: Notebook - Parcelamento disponível",
}

updated, err := client.Cobranca.UpdateCharge(ctx, txID, updateReq)
```

### Exemplo 3: Trocar CPF por CNPJ

```go
// Primeiro, busca dados atuais
charge, _ := client.Cobranca.GetCharge(ctx, txID)

// Atualiza para CNPJ
updateReq := &cobranca.UpdateChargeRequest{
    Devedor: &cobranca.Devedor{
        CNPJ: "12345678000195",
        Nome: charge.Devedor.Nome,
    },
}

updated, err := client.Cobranca.UpdateCharge(ctx, txID, updateReq)
```

## Campo Revisao

O campo `Revisao` rastreia atualizações:
- **0** - Cobrança original
- **1** - Primeira atualização
- **2+** - Múltiplas atualizações

Útil para:
- Detectar se cobrança foi modificada
- Auditoria de mudanças
- Controle de versão

## Possíveis Erros

| Erro | Causa | Solução |
|------|-------|---------|
| `Cobrança não encontrada` | TxID inválido | Verificar TxID |
| `Cobrança não pode ser atualizada` | Status diferente de ATIVA | Apenas ATIVAS podem ser atualizadas |
| `Campo não pode ser modificado` | Tentou alterar Valor ou Chave | Remover campos imutáveis |
| `Validação falhou` | CPF/CNPJ inválido | Corrigir formato |

## Referência da API

- [Documentação Oficial - Atualizar Cobrança](https://developers.inter.co/references/pix#tag/Cobranca-Imediata/operation/PixUpdateCharge)

## Cenários Relacionados

- [`01_create_simple`](../01_create_simple/) - Criar cobrança
- [`03_get_charge`](../03_get_charge/) - Consultar estado atual
- [`06_cancel_charge`](../06_cancel_charge/) - Cancelar cobrança
- [`07_complete_workflow`](../07_complete_workflow/) - Fluxo completo

## Próximos Passos

1. ✅ Use UpdateCharge para corrigir informações
2. ✅ Implemente auditoria via campo Revisao
3. ✅ Teste [`06_cancel_charge`](../06_cancel_charge/) para cancelamento
