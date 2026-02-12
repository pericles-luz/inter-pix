# Cenário: Cobrança com Recursos Avançados

**Categoria**: Caso Avançado
**Operações API**: CreateCharge (POST) + GetCharge (GET)
**Complexidade**: Moderada

## Descrição

Este cenário demonstra recursos avançados da API de Pix Cobrança: uso de CNPJ (ao invés de CPF), array de informações adicionais estruturadas, expiração customizada e mensagem detalhada ao pagador. Ideal para cobranças B2B e rastreabilidade completa.

## Pré-requisitos

1. Credenciais do Banco Inter sandbox configuradas em `.env`
2. Chave Pix ativa configurada no ambiente (`INTER_PIX_KEY`)

Ver [`../../SETUP.md`](../../SETUP.md) para instruções detalhadas.

## O Que Este Cenário Testa

- ✅ Uso de CNPJ ao invés de CPF
- ✅ Array de InfoAdicionais (metadados estruturados)
- ✅ Múltiplos campos adicionais
- ✅ Expiração customizada (7200 segundos = 2 horas)
- ✅ Mensagem detalhada ao pagador
- ✅ Preservação de campos opcionais

## Recursos Avançados Demonstrados

### 1. CNPJ para Empresas

```go
Devedor: &cobranca.Devedor{
    CNPJ: "12345678000195",  // 14 dígitos
    Nome: "Empresa Teste LTDA",
}
```

**Quando usar**:
- Cobranças B2B (empresa para empresa)
- Notas fiscais eletrônicas
- Contabilidade empresarial

### 2. InfoAdicionais (Metadados)

```go
InfoAdicionais: []cobranca.InfoAdicional{
    {Nome: "Pedido", Valor: "#98765"},
    {Nome: "Nota Fiscal", Valor: "NF-e 123456"},
    {Nome: "Produto", Valor: "Licença de Software"},
    {Nome: "Validade", Valor: "12 meses"},
}
```

**Quando usar**:
- Rastreabilidade de pedidos
- Vincular NF-e
- Detalhes do produto/serviço
- Auditoria e compliance

### 3. Expiração Customizada

```go
Calendario: cobranca.Calendario{
    Expiracao: 7200,  // 2 horas
}
```

**Limites**:
- Mínimo: 1 segundo
- Máximo: Conforme política do banco
- Recomendado: 3600 (1h) a 86400 (24h)

### 4. Mensagem Detalhada

```go
SolicitacaoPagador: "Pedido #98765 - Nota Fiscal 123456"
```

Aparece na tela de pagamento do app bancário.

## Comportamento Esperado

### Exemplo de Saída

```
=====================================
Cenário: 10_with_additional_info
Descrição: Criar cobrança com recursos avançados
Categoria: Caso Avançado
=====================================

Recursos avançados demonstrados:
  • Uso de CNPJ ao invés de CPF
  • Array de InfoAdicionais
  • Múltiplos campos adicionais

Passo 1: Criar cobrança com recursos avançados...
✓ Cobrança criada com sucesso

Detalhes da Cobrança:
═════════════════════════════════════
  TxID: abc123...
  Status: ATIVA
  Valor: R$ 150.00
  Expiração: 7200 segundos (2 horas)

Devedor (Empresa):
─────────────────────────────────────
  CNPJ: 12345678000195
  Razão Social: Empresa Teste LTDA

Solicitação ao Pagador:
─────────────────────────────────────
  Pedido #98765 - Nota Fiscal 123456

Informações Adicionais:
─────────────────────────────────────
  1. Pedido: #98765
  2. Nota Fiscal: NF-e 123456
  3. Produto: Licença de Software - Plano Enterprise
  4. Validade: 12 meses

✓ Total de 4 informações adicionais anexadas

Passo 2: Consultar cobrança para verificar campos...
✓ Cobrança consultada

Verificação de Campos:
─────────────────────────────────────
  ✓ CNPJ preservado: 12345678000195
  ✓ InfoAdicionais preservados: 4 itens
  ✓ SolicitacaoPagador preservado
  ✓ Expiração customizada preservada: 2 horas

✓ Cenário executado com sucesso!
=====================================
```

## Executando Este Cenário

```bash
cd scenarios/cobranca/10_with_additional_info
go run main.go
```

## Casos de Uso Práticos

### 1. E-commerce B2B

```go
req := &cobranca.CreateChargeRequest{
    Devedor: &cobranca.Devedor{
        CNPJ: empresaCNPJ,
        Nome: empresaRazaoSocial,
    },
    InfoAdicionais: []cobranca.InfoAdicional{
        {Nome: "Pedido", Valor: orderID},
        {Nome: "NF-e", Valor: nfeNumber},
        {Nome: "Vendedor", Valor: sellerName},
        {Nome: "Prazo Entrega", Valor: deliveryDays},
    },
}
```

### 2. SaaS / Licenciamento

```go
req := &cobranca.CreateChargeRequest{
    InfoAdicionais: []cobranca.InfoAdicional{
        {Nome: "Plano", Valor: "Enterprise"},
        {Nome: "Usuários", Valor: "50"},
        {Nome: "Período", Valor: "Anual"},
        {Nome: "Renovação", Valor: "2025-12-31"},
    },
    Calendario: cobranca.Calendario{
        Expiracao: 86400, // 24 horas para pagar
    },
}
```

### 3. Serviços Profissionais

```go
req := &cobranca.CreateChargeRequest{
    Devedor: &cobranca.Devedor{
        CNPJ: clienteCNPJ,
        Nome: clienteNome,
    },
    InfoAdicionais: []cobranca.InfoAdicional{
        {Nome: "Serviço", Valor: "Consultoria Técnica"},
        {Nome: "Projeto", Valor: "Migração Cloud"},
        {Nome: "Horas", Valor: "40h"},
        {Nome: "Responsável", Valor: "João Silva"},
    },
    SolicitacaoPagador: fmt.Sprintf("Projeto %s - %s horas", projectName, hours),
}
```

## Estrutura de InfoAdicional

### Formato

```go
type InfoAdicional struct {
    Nome  string  // Chave/rótulo (max 50 caracteres)
    Valor string  // Valor/conteúdo (max 200 caracteres)
}
```

### Limites

- **Máximo de itens**: Conforme documentação da API (geralmente 10-20)
- **Comprimento Nome**: Até 50 caracteres
- **Comprimento Valor**: Até 200 caracteres

### Boas Práticas

#### ✅ Faça

```go
{Nome: "Pedido", Valor: "#12345"}
{Nome: "NF-e", Valor: "35200312345678901234567890123456789012"}
{Nome: "Produto", Valor: "Notebook Dell Inspiron 15"}
```

#### ❌ Evite

```go
{Nome: "info", Valor: "dados"}  // Muito genérico
{Nome: "X", Valor: "Y"}  // Não descritivo
{Nome: "Descrição muito longa que ultrapassa limite...", Valor: "..."}
```

## CPF vs CNPJ

### Quando Usar CPF

```go
Devedor: &cobranca.Devedor{
    CPF:  "12345678909",  // 11 dígitos
    Nome: "João Silva",
}
```

- Pessoa física
- B2C (business to consumer)
- Transações simples

### Quando Usar CNPJ

```go
Devedor: &cobranca.Devedor{
    CNPJ: "12345678000195",  // 14 dígitos
    Nome: "Empresa LTDA",
}
```

- Pessoa jurídica
- B2B (business to business)
- Necessário para NF-e
- Contabilidade empresarial

### ⚠️ Importante

- **Não use CPF e CNPJ juntos** na mesma cobrança
- API retorna erro se ambos forem fornecidos
- Escolha um baseado no tipo de devedor

## Possíveis Erros

| Erro | Causa | Solução |
|------|-------|---------|
| `CPF e CNPJ simultâneos` | Ambos fornecidos | Usar apenas um |
| `CNPJ inválido` | Formato incorreto | Validar formato (14 dígitos) |
| `InfoAdicionais muito grande` | Array excede limite | Reduzir quantidade |
| `Nome muito longo` | > 50 caracteres | Encurtar |
| `Valor muito longo` | > 200 caracteres | Resumir |

## Validação de CNPJ

### Formato Válido

- **14 dígitos numéricos**
- Sem pontos, hífens ou barras
- Exemplo: `12345678000195`

### Formato Inválido

- ❌ `12.345.678/0001-95` (com formatação)
- ❌ `12345678` (muito curto)
- ❌ `ABCD12345678000195` (caracteres não numéricos)

### Validação em Go

```go
func isValidCNPJ(cnpj string) bool {
    // Remove formatação
    cnpj = strings.ReplaceAll(cnpj, ".", "")
    cnpj = strings.ReplaceAll(cnpj, "/", "")
    cnpj = strings.ReplaceAll(cnpj, "-", "")

    // Verifica comprimento
    if len(cnpj) != 14 {
        return false
    }

    // Verifica se é numérico
    _, err := strconv.ParseInt(cnpj, 10, 64)
    return err == nil
}
```

## Referência da API

- [Documentação Oficial - Criar Cobrança](https://developers.inter.co/references/pix#tag/Cobranca-Imediata/operation/PixCreateCharge)
- [Schema da API](https://developers.inter.co/references/pix#tag/Cobranca-Imediata/operation/PixCreateCharge!in=body&path=infoAdicionais&t=request)

## Cenários Relacionados

- [`01_create_simple`](../01_create_simple/) - Criação básica (com CPF)
- [`03_get_charge`](../03_get_charge/) - Consultar campos opcionais
- [`07_complete_workflow`](../07_complete_workflow/) - Fluxo completo

## Próximos Passos

1. ✅ Use CNPJ para cobranças B2B
2. ✅ Implemente InfoAdicionais para rastreabilidade
3. ✅ Customize expiração conforme necessidade
4. ✅ Valide CNPJ antes de enviar

## Notas Técnicas

### Persistência de InfoAdicionais

- API pode não retornar InfoAdicionais em todos endpoints
- Alguns campos opcionais são "write-only"
- Sempre armazene localmente se precisar depois
- Use GetCharge para verificar o que foi preservado

### Performance

- InfoAdicionais não afeta performance significativamente
- Array pequeno (< 10 itens) é recomendado
- Não use para dados grandes (use banco de dados local)

### Segurança

- **Não inclua dados sensíveis** em InfoAdicionais
- Evite: senhas, tokens, dados bancários
- InfoAdicionais pode ser visível em logs/auditorias
- Use para metadados públicos apenas

## Troubleshooting

### InfoAdicionais Não Retornados

**Causa**: Campo opcional não garantido no response.

**Solução**: Armazene localmente ao criar cobrança.

### CNPJ Rejeitado

**Causa**: Formato inválido ou não numérico.

**Solução**:
```go
// Remove formatação antes de enviar
cnpj = strings.ReplaceAll(cnpj, ".", "")
cnpj = strings.ReplaceAll(cnpj, "/", "")
cnpj = strings.ReplaceAll(cnpj, "-", "")
```

### Array Muito Grande

**Causa**: Excedeu limite de InfoAdicionais.

**Solução**: Reduza quantidade ou use campos mais concisos.
