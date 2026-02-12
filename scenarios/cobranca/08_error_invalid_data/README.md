# Cenário: Erros de Validação de Dados

**Categoria**: Erro
**Operações API**: CreateCharge (POST) com dados inválidos
**Complexidade**: Simples

## Descrição

Este cenário testa validações da API enviando propositalmente dados inválidos. Demonstra como a API responde a erros de validação e ajuda a implementar tratamento de erros robusto na aplicação.

**IMPORTANTE**: Neste cenário, os erros são **ESPERADOS**. O sucesso do cenário significa que as validações estão funcionando corretamente.

## Pré-requisitos

1. Credenciais do Banco Inter sandbox configuradas em `.env`

Ver [`../../SETUP.md`](../../SETUP.md) para instruções.

## O Que Este Cenário Testa

- ✅ Validação de campos obrigatórios
- ✅ Validação de formato de valores
- ✅ Validação de regras de negócio
- ✅ Mensagens de erro da API
- ✅ Tratamento gracioso de erros

## Testes Executados

### Teste 1: Chave Pix Faltando

```go
req := &cobranca.CreateChargeRequest{
    // Chave omitida propositalmente
    Valor: cobranca.Valor{Original: "10.00"},
    // ...
}

_, err := client.Cobranca.CreateCharge(ctx, req)
// Espera: erro "Chave é obrigatória"
```

**Valida**: Campo obrigatório

### Teste 2: Valor Vazio

```go
req := &cobranca.CreateChargeRequest{
    Valor: cobranca.Valor{Original: ""},  // Vazio
    // ...
}
```

**Valida**: Valor deve ser fornecido

### Teste 3: CPF e CNPJ Simultâneos

```go
Devedor: &cobranca.Devedor{
    CPF:  "12345678909",
    CNPJ: "12345678000195",  // Ambos fornecidos
}
```

**Valida**: CPF e CNPJ são mutuamente exclusivos

### Teste 4: Expiração Negativa

```go
Calendario: cobranca.Calendario{
    Expiracao: -100,  // Negativa
}
```

**Valida**: Valores numéricos devem ser positivos

### Teste 5: TxID com Formato Inválido

```go
TxID: "INVALID@TXID#WITH$SPECIAL%CHARS"
```

**Valida**: Formato de campos especiais

## Exemplo de Saída

```
=====================================
Cenário: 08_error_invalid_data
Descrição: Testar validações e erros de dados inválidos
Categoria: Erro
=====================================

Este cenário testa validações e demonstra
como a API responde a dados inválidos.

IMPORTANTE: Erros são ESPERADOS neste cenário!

Teste 1: Chave Pix faltando (campo obrigatório)
────────────────────────────────────────────────
⚠ Erro esperado: campo 'chave' é obrigatório
✓ Validação funcionou: Chave Pix é obrigatória

Teste 2: Valor vazio (campo obrigatório)
────────────────────────────────────────────────
⚠ Erro esperado: campo 'valor' é obrigatório
✓ Validação funcionou: Valor é obrigatório

[... mais testes ...]

RESUMO DOS TESTES
Total de testes executados: 5
Erros de validação detectados: 5

✓ Cenário executado com sucesso!

Validações testadas:
  ✓ Campos obrigatórios (Chave, Valor)
  ✓ Exclusividade CPF/CNPJ
  ✓ Valores numéricos válidos
  ✓ Formato de campos
=====================================
```

## Executando Este Cenário

```bash
cd scenarios/cobranca/08_error_invalid_data
go run main.go
```

## Campos Obrigatórios

| Campo | Obrigatório | Validação |
|-------|-------------|-----------|
| `Chave` | ✅ Sim | Não pode ser vazio |
| `Valor.Original` | ✅ Sim | Formato decimal, > 0 |
| `Calendario.Expiracao` | ✅ Sim | Inteiro positivo |
| `Devedor.CPF` ou `CNPJ` | ✅ Sim | Um dos dois (não ambos) |
| `Devedor.Nome` | ✅ Sim | Não pode ser vazio |

## Regras de Validação

### 1. CPF e CNPJ Mutuamente Exclusivos

❌ **Inválido**:
```go
Devedor: &cobranca.Devedor{
    CPF:  "12345678909",
    CNPJ: "12345678000195",  // Erro!
}
```

✅ **Válido**:
```go
// Opção 1: Apenas CPF
Devedor: &cobranca.Devedor{
    CPF: "12345678909",
}

// Opção 2: Apenas CNPJ
Devedor: &cobranca.Devedor{
    CNPJ: "12345678000195",
}
```

### 2. Valor Decimal

❌ **Inválido**:
```go
Valor: cobranca.Valor{
    Original: "R$ 10,00",    // Com símbolo e vírgula
    // ou ""                // Vazio
    // ou "abc"             // Não numérico
}
```

✅ **Válido**:
```go
Valor: cobranca.Valor{
    Original: "10.00",  // Decimal com ponto
}
```

### 3. Expiração Positiva

❌ **Inválido**:
```go
Calendario: cobranca.Calendario{
    Expiracao: 0,      // Zero
    // ou -100          // Negativo
}
```

✅ **Válido**:
```go
Calendario: cobranca.Calendario{
    Expiracao: 3600,   // Positivo (1 hora)
}
```

### 4. TxID Alfanumérico (32 chars)

❌ **Inválido**:
```go
TxID: "ABC"                              // Muito curto
TxID: "ABC@123"                          // Caractere especial
TxID: "TOO_LONG_TXID_MORE_THAN_32..."   // Muito longo
```

✅ **Válido**:
```go
TxID: "ABCDEF1234567890ABCDEF1234567890"  // 32 chars alfanuméricos
```

## Validação Client-Side

### Exemplo: Validação Antes de Enviar

```go
func validateChargeRequest(req *CreateChargeRequest) error {
    // Validar Chave
    if req.Chave == "" {
        return errors.New("chave é obrigatória")
    }

    // Validar Valor
    if req.Valor.Original == "" {
        return errors.New("valor é obrigatório")
    }

    valor, err := strconv.ParseFloat(req.Valor.Original, 64)
    if err != nil || valor <= 0 {
        return errors.New("valor deve ser número positivo")
    }

    // Validar CPF/CNPJ
    if req.Devedor == nil {
        return errors.New("devedor é obrigatório")
    }

    if req.Devedor.CPF != "" && req.Devedor.CNPJ != "" {
        return errors.New("forneça CPF OU CNPJ, não ambos")
    }

    if req.Devedor.CPF == "" && req.Devedor.CNPJ == "" {
        return errors.New("CPF ou CNPJ é obrigatório")
    }

    // Validar Expiração
    if req.Calendario.Expiracao <= 0 {
        return errors.New("expiração deve ser positiva")
    }

    // Validar TxID (se fornecido)
    if req.TxID != "" {
        if len(req.TxID) != 32 {
            return errors.New("TxID deve ter 32 caracteres")
        }

        if !isAlphanumeric(req.TxID) {
            return errors.New("TxID deve ser alfanumérico")
        }
    }

    return nil
}

func isAlphanumeric(s string) bool {
    for _, char := range s {
        if !((char >= 'a' && char <= 'z') ||
             (char >= 'A' && char <= 'Z') ||
             (char >= '0' && char <= '9')) {
            return false
        }
    }
    return true
}
```

## Tratamento de Erros

### Pattern Básico

```go
charge, err := client.Cobranca.CreateCharge(ctx, req)
if err != nil {
    // Log do erro
    log.Printf("Erro ao criar cobrança: %v", err)

    // Responde ao usuário com mensagem amigável
    return fmt.Errorf("não foi possível criar cobrança: verifique os dados fornecidos")
}
```

### Pattern Avançado

```go
charge, err := client.Cobranca.CreateCharge(ctx, req)
if err != nil {
    errMsg := err.Error()

    // Trata erros específicos
    switch {
    case strings.Contains(errMsg, "chave"):
        return errors.New("chave Pix inválida ou não cadastrada")

    case strings.Contains(errMsg, "valor"):
        return errors.New("valor da cobrança é inválido")

    case strings.Contains(errMsg, "cpf") || strings.Contains(errMsg, "cnpj"):
        return errors.New("CPF ou CNPJ inválido")

    case strings.Contains(errMsg, "400"):
        return errors.New("dados inválidos - verifique os campos fornecidos")

    default:
        return fmt.Errorf("erro ao criar cobrança: %w", err)
    }
}
```

## Mensagens de Erro Comuns

| Erro da API | Significado | Ação |
|-------------|-------------|------|
| `campo 'chave' é obrigatório` | Chave Pix não fornecida | Adicionar campo Chave |
| `campo 'valor' é obrigatório` | Valor não fornecido | Adicionar campo Valor |
| `cpf e cnpj não podem ser fornecidos juntos` | Ambos fornecidos | Remover um deles |
| `formato inválido` | Dado não atende especificação | Corrigir formato |
| `400 Bad Request` | Erro genérico de validação | Revisar todos os campos |

## Referência da API

- [Documentação - Criar Cobrança](https://developers.inter.co/references/pix#tag/Cobranca-Imediata/operation/PixCreateCharge)
- [Códigos de Erro HTTP](https://developer.mozilla.org/en-US/docs/Web/HTTP/Status)

## Cenários Relacionados

- [`01_create_simple`](../01_create_simple/) - Criação bem-sucedida
- [`09_error_not_found`](../09_error_not_found/) - Erro 404
- [`02_create_with_txid`](../02_create_with_txid/) - TxID válido

## Próximos Passos

1. ✅ Implemente validação client-side
2. ✅ Adicione mensagens de erro amigáveis
3. ✅ Teste edge cases na sua aplicação
4. ✅ Configure logging de erros

## Boas Práticas

### ✅ Faça

- Valide dados antes de enviar para API
- Use mensagens de erro claras para usuários
- Faça log de erros para debugging
- Trate erros de validação graciosamente

### ❌ Não Faça

- Ignorar erros de validação
- Expor mensagens técnicas ao usuário
- Retentar indefinidamente em erro de validação
- Assumir que dados do usuário são sempre válidos
