# Cenário: Erro 404 - Cobrança Não Encontrada

**Categoria**: Erro
**Operações API**: GetCharge (GET)
**Complexidade**: Simples

## Descrição

Este cenário demonstra o tratamento adequado de erros 404 (Not Found) ao consultar uma cobrança que não existe. É essencial para criar aplicações robustas que lidam graciosamente com TxIDs inválidos ou cobranças já removidas do sistema.

## Pré-requisitos

1. Credenciais do Banco Inter sandbox configuradas em `.env`
2. Acesso à API sandbox do Inter

Ver [`../../SETUP.md`](../../SETUP.md) para instruções detalhadas de configuração.

## O Que Este Cenário Testa

- ✅ Requisição com TxID inexistente
- ✅ Recebimento de erro 404 da API
- ✅ Tratamento gracioso do erro
- ✅ Análise e interpretação da mensagem de erro
- ✅ Evitar crashes por erros não tratados

## Comportamento Esperado

### Execução Bem-Sucedida

Quando executado com sucesso, este cenário deve:

1. **Tentar consultar** cobrança com TxID fictício (formato válido mas inexistente)
2. **Receber erro 404** da API
3. **Tratar o erro** sem crash
4. **Analisar o erro** e identificar como 404 Not Found
5. **Exibir mensagem** informativa sobre o erro

**IMPORTANTE**: Neste cenário, receber o erro **É** o comportamento esperado. O sucesso do cenário significa que o erro foi tratado corretamente.

### Exemplo de Saída

```
=====================================
Cenário: 09_error_not_found
Descrição: Tratamento de erro 404 - Cobrança não encontrada
Categoria: Erro
=====================================

Passo 1: Tentar consultar cobrança com TxID inexistente...
  TxID fictício: 00000000000000000000000000000000

⚠ Erro esperado recebido: HTTP 404: Cobrança não encontrada

Análise do erro:
─────────────────────────────────────
✓ Tipo: Erro 404 Not Found
✓ Significado: Cobrança não existe no sistema
✓ Ação: TxID inválido ou cobrança já removida

✓ Erro foi tratado corretamente!

Observações:
  • Sempre valide erros ao consultar cobranças
  • Erro 404 indica que TxID não existe
  • Cobrança pode ter sido removida ou nunca existiu
  • Tratamento gracioso evita crashes da aplicação

=====================================
Cenário concluído!
=====================================
```

## Possíveis Erros

| Erro | Causa | Solução |
|------|-------|---------|
| `Erro ao criar cliente` | Arquivo `.env` faltando | Ver [`../../SETUP.md`](../../SETUP.md) |
| `Cenário falhou: esperava erro 404...` | TxID fictício existe (improvável) | Use outro TxID fictício |
| Erro diferente de 404 | Problema de conectividade ou API | Verificar acesso à API sandbox |

## Executando Este Cenário

### Do Diretório do Cenário

```bash
cd scenarios/cobranca/09_error_not_found
go run main.go
```

### Do Diretório Raiz do Projeto

```bash
cd scenarios/cobranca/09_error_not_found && go run main.go
```

## Quando Ocorre Erro 404

### Causas Comuns

1. **TxID não existe**: Nunca foi criada cobrança com esse TxID
2. **TxID inválido**: Formato incorreto ou caracteres inválidos
3. **Cobrança removida**: Expirou e foi removida do sistema
4. **Typo**: Erro de digitação no TxID

### Diferença entre Erros

| Status | Significado | Causa |
|--------|-------------|-------|
| **404** | Not Found | TxID não existe ou foi removido |
| **400** | Bad Request | Formato de TxID inválido |
| **401** | Unauthorized | Falha de autenticação |
| **403** | Forbidden | Sem permissão para acessar |

## Tratamento de Erros Recomendado

### Pattern Básico

```go
charge, err := client.Cobranca.GetCharge(ctx, txID)
if err != nil {
    if strings.Contains(err.Error(), "404") {
        // Cobrança não encontrada
        log.Println("TxID não existe:", txID)
        return ErrChargeNotFound
    }

    // Outro tipo de erro
    return fmt.Errorf("erro ao consultar cobrança: %w", err)
}

// Cobrança encontrada, continua processamento
processCharge(charge)
```

### Pattern com Type Assertion (se SDK suportar)

```go
charge, err := client.Cobranca.GetCharge(ctx, txID)
if err != nil {
    var apiErr *interpix.APIError
    if errors.As(err, &apiErr) {
        switch apiErr.StatusCode {
        case 404:
            return ErrChargeNotFound
        case 401:
            return ErrUnauthorized
        default:
            return fmt.Errorf("erro da API: %w", err)
        }
    }

    return fmt.Errorf("erro desconhecido: %w", err)
}
```

### Pattern com Retry (para erros temporários)

```go
const maxRetries = 3

for i := 0; i < maxRetries; i++ {
    charge, err := client.Cobranca.GetCharge(ctx, txID)
    if err == nil {
        return charge, nil
    }

    // Não retenta em 404 (erro permanente)
    if strings.Contains(err.Error(), "404") {
        return nil, ErrChargeNotFound
    }

    // Retenta em erros temporários (5xx, timeout)
    if i < maxRetries-1 {
        time.Sleep(time.Second * time.Duration(i+1))
        continue
    }

    return nil, err
}
```

## Casos de Uso Práticos

### 1. Validar TxID de Webhook

```go
func handleWebhook(txID string) error {
    charge, err := client.Cobranca.GetCharge(ctx, txID)
    if err != nil {
        if is404(err) {
            // TxID do webhook não existe (possível fraude)
            log.Warn("Webhook com TxID inválido:", txID)
            return nil // Ignora webhook
        }
        return err
    }

    // Processa pagamento válido
    return processPayment(charge)
}
```

### 2. Verificar Existência Antes de Atualizar

```go
func safeUpdateCharge(txID string, updates *UpdateRequest) error {
    // Verifica se existe primeiro
    _, err := client.Cobranca.GetCharge(ctx, txID)
    if err != nil {
        if is404(err) {
            return fmt.Errorf("não é possível atualizar: cobrança não existe")
        }
        return err
    }

    // Existe, pode atualizar
    return client.Cobranca.UpdateCharge(ctx, txID, updates)
}
```

### 3. Listar com Tratamento de Erros

```go
func getMultipleCharges(txIDs []string) []*Charge {
    var charges []*Charge

    for _, txID := range txIDs {
        charge, err := client.Cobranca.GetCharge(ctx, txID)
        if err != nil {
            if is404(err) {
                log.Printf("TxID %s não encontrado, pulando...", txID)
                continue // Pula e continua com próximo
            }

            log.Printf("Erro ao consultar %s: %v", txID, err)
            continue
        }

        charges = append(charges, charge)
    }

    return charges
}
```

## Referência da API

- [Documentação Oficial - Consultar Cobrança](https://developers.inter.co/references/pix#tag/Cobranca-Imediata/operation/PixGetCharge)
- [Códigos de Status HTTP](https://developer.mozilla.org/en-US/docs/Web/HTTP/Status)

## Cenários Relacionados

- [`03_get_charge`](../03_get_charge/) - Consulta bem-sucedida
- [`08_error_invalid_data`](../08_error_invalid_data/) - Erros de validação (400)
- [`07_complete_workflow`](../07_complete_workflow/) - Fluxo completo com tratamento de erros

## Próximos Passos

Após entender este cenário:

1. ✅ Implemente tratamento de erro em sua aplicação
2. ✅ Teste com TxIDs inválidos em ambiente controlado
3. ✅ Veja [`08_error_invalid_data`](../08_error_invalid_data/) para outros erros
4. ✅ Explore [`07_complete_workflow`](../07_complete_workflow/) com error handling

## Notas Técnicas

### Formato Válido de TxID

Um TxID válido tem:
- **Comprimento**: Exatamente 32 caracteres
- **Caracteres**: a-z, A-Z, 0-9
- **Formato**: Alfanumérico, sem caracteres especiais
- **Exemplo**: `abc123def456ghi789jkl012mno345pq`

### Formato Inválido de TxID

Retorna **400 Bad Request** (não 404):
- Comprimento diferente de 32
- Caracteres especiais (@, #, -, _, etc.)
- Espaços ou quebras de linha
- String vazia ou null

### Ciclo de Vida da Cobrança

1. **ATIVA** → Recém-criada, disponível para consulta
2. **CONCLUIDA** → Paga, disponível por período de retenção
3. **REMOVIDA_*** → Cancelada ou expirada, disponível por pouco tempo
4. **Removida do sistema** → Não mais consultável (404)

### Retenção de Dados

Após remover a cobrança:
- Sandbox: Retenção curta (dias)
- Produção: Retenção mais longa (conforme regulamento)
- Após período: 404 Not Found

## Troubleshooting

### Erro: "Cenário falhou: esperava erro 404..."

**Causa**: TxID fictício usado existe no sistema (muito improvável).

**Solução**:
1. Troque o TxID fictício por outro (ex: use apenas zeros)
2. Confirme que não criou cobrança com esse TxID antes

### Recebeu Erro Diferente de 404

**Causa**: Problema de conectividade ou autenticação.

**Solução**:
1. Verifique se credenciais estão corretas
2. Confirme conectividade com API sandbox
3. Tente cenário [`01_create_simple`](../01_create_simple/) primeiro

### Não Recebeu Nenhum Erro

**Causa**: Improvável, mas TxID pode existir.

**Solução**:
1. Use TxID diferente (ex: 32 zeros)
2. Verifique logs da API se debug estiver ativo

## Boas Práticas

### ✅ Faça

- Sempre trate erros ao consultar cobranças
- Diferencie entre erros permanentes (404) e temporários (5xx)
- Use logs para rastrear TxIDs não encontrados
- Valide formato de TxID antes de fazer requisição

### ❌ Não Faça

- Ignorar erros silenciosamente
- Retentar indefinidamente em erro 404
- Assumir que TxID sempre existe
- Crashar aplicação por erro não tratado
