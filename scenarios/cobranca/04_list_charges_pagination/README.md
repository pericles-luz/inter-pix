# Cenário: Listar Cobranças com Paginação e Filtros

**Categoria**: Happy Path
**Operações API**: ListCharges (GET)
**Complexidade**: Moderada

## Descrição

Este cenário demonstra como listar cobranças com paginação e filtros. A operação ListCharges é essencial para recuperar múltiplas cobranças de um período, navegando por páginas e aplicando filtros por status.

## Pré-requisitos

1. Credenciais do Banco Inter sandbox configuradas em `.env`
2. Cobranças criadas previamente (execute [`01_create_simple`](../01_create_simple/) antes)

Ver [`../../SETUP.md`](../../SETUP.md) para instruções detalhadas de configuração.

## O Que Este Cenário Testa

- ✅ Listagem de cobranças em período de 30 dias
- ✅ Paginação (múltiplas páginas de resultados)
- ✅ Filtro por status (ATIVA, CONCLUIDA, etc.)
- ✅ Parsing de metadados de paginação
- ✅ Navegação entre páginas

## Comportamento Esperado

### Execução Bem-Sucedida

1. **Listar primeira página** de cobranças (5 itens)
2. **Buscar próxima página** se houver mais resultados
3. **Filtrar por status** ATIVA
4. **Exibir resumo** de cada cobrança

### Exemplo de Saída

```
=====================================
Cenário: 04_list_charges_pagination
Descrição: Listar cobranças com paginação e filtros
Categoria: Happy Path
=====================================

Passo 1: Listar cobranças dos últimos 30 dias...
✓ Listagem realizada com sucesso
  Total de cobranças: 12
  Cobranças retornadas: 5
  Página atual: 0

Cobranças na página 1:
─────────────────────────────────────
1. TxID: abc123...
   Status: ATIVA
   Valor: R$ 10.00
   Criação: 2024-01-15T10:30:00Z
   Devedor: Usuario Teste

[... mais cobranças ...]

Passo 2: Buscar próxima página...
✓ Página 2 carregada
  Cobranças retornadas: 5

Passo 3: Filtrar apenas cobranças ATIVAS...
✓ Filtro aplicado com sucesso
  Cobranças ATIVAS encontradas: 8

✓ Cenário executado com sucesso!
=====================================
```

## Executando Este Cenário

```bash
cd scenarios/cobranca/04_list_charges_pagination
go run main.go
```

## Parâmetros de Listagem

### Obrigatórios

| Parâmetro | Tipo | Descrição |
|-----------|------|-----------|
| `Inicio` | string | Data/hora inicial (ISO 8601) |
| `Fim` | string | Data/hora final (ISO 8601) |

### Opcionais

| Parâmetro | Tipo | Descrição | Padrão |
|-----------|------|-----------|--------|
| `PaginaAtual` | int | Número da página (0-indexed) | 0 |
| `ItensPorPagina` | int | Itens por página (1-100) | 100 |
| `Status` | string | Filtro por status | todos |
| `CPF` | string | Filtro por CPF do devedor | - |
| `CNPJ` | string | Filtro por CNPJ do devedor | - |

## Status Disponíveis para Filtro

- `ATIVA` - Aguardando pagamento
- `CONCLUIDA` - Paga
- `REMOVIDA_PELO_USUARIO_RECEBEDOR` - Cancelada
- `REMOVIDA_PELO_PSP` - Removida pelo sistema

## Uso Prático

### Exemplo 1: Listar Todas as Cobranças Ativas

```go
params := &cobranca.ListChargesParams{
    Inicio:         "2024-01-01T00:00:00Z",
    Fim:            "2024-01-31T23:59:59Z",
    Status:         "ATIVA",
    ItensPorPagina: 50,
}

result, err := client.Cobranca.ListCharges(ctx, params)
```

### Exemplo 2: Navegar Todas as Páginas

```go
page := 0
for {
    params := &cobranca.ListChargesParams{
        Inicio:         inicio,
        Fim:            fim,
        PaginaAtual:    page,
        ItensPorPagina: 100,
    }

    result, err := client.Cobranca.ListCharges(ctx, params)
    if err != nil || len(result.Cob) == 0 {
        break
    }

    // Processa cobranças
    for _, charge := range result.Cob {
        processCharge(charge)
    }

    page++
}
```

### Exemplo 3: Buscar Cobranças de um CPF

```go
params := &cobranca.ListChargesParams{
    Inicio: inicio,
    Fim:    fim,
    CPF:    "12345678909",
}

result, err := client.Cobranca.ListCharges(ctx, params)
```

## Limites da API

- **Período máximo**: 90 dias
- **Itens por página**: Máximo 100
- **Taxa de requisição**: Conforme rate limit do sandbox

## Possíveis Erros

| Erro | Causa | Solução |
|------|-------|---------|
| `Período inválido` | Data início > data fim | Inverter datas |
| `Período muito longo` | Mais de 90 dias | Reduzir período |
| `ItensPorPagina inválido` | Valor > 100 | Usar máximo 100 |

## Referência da API

- [Documentação Oficial - Listar Cobranças](https://developers.inter.co/references/pix#tag/Cobranca-Imediata/operation/PixListCharges)

## Cenários Relacionados

- [`01_create_simple`](../01_create_simple/) - Criar cobranças para listar
- [`03_get_charge`](../03_get_charge/) - Consultar cobrança específica
- [`07_complete_workflow`](../07_complete_workflow/) - Fluxo completo

## Próximos Passos

1. ✅ Use ListCharges para monitorar cobranças ativas
2. ✅ Implemente paginação em sua aplicação
3. ✅ Combine com GetCharge para detalhes completos
