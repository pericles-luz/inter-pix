# Roteiros de Testes - Inter Pix SDK

Este diretório contém roteiros de testes abrangentes para o SDK Inter Pix, baseados na [documentação oficial do Banco Inter](https://developers.inter.co/references/pix).

## Propósito

Os roteiros de teste servem para:

- **Validação de Integração**: Testar operações reais da API no ambiente sandbox
- **Documentação Executável**: Demonstrar uso correto de cada operação da API
- **Debugging e Troubleshooting**: Identificar problemas de configuração ou integração
- **Cobertura Completa**: Testar happy paths, erros e edge cases

## Diferença entre `examples/` e `scenarios/`

| Aspecto | examples/ | scenarios/ |
|---------|-----------|-----------|
| **Propósito** | Onboarding, começar rápido | Testes, validação |
| **Escopo** | Uso básico | Casos abrangentes |
| **Saída** | Simples | Detalhada com passos |
| **Cobertura** | Happy path | Happy + errors + edge cases |
| **Objetivo** | Mostrar como usar | Validar que funciona |

## Quick Start

### 1. Configuração Inicial

Antes de executar os cenários, configure suas credenciais:

```bash
# Copie o arquivo de exemplo
cp .env.example .env

# Edite o .env com suas credenciais do Banco Inter (sandbox)
# Ver SETUP.md para instruções detalhadas
```

**Consulte [`SETUP.md`](./SETUP.md) para guia completo de configuração.**

### 2. Executar um Cenário Individual

```bash
# Do diretório raiz do projeto
cd scenarios/cobranca/01_create_simple
go run main.go
```

### 3. Executar Todos os Cenários

```bash
# Do diretório scenarios/
./run_all_cobranca.sh
```

## Cenários Disponíveis

### Pix Cobrança (10 cenários) ✅

Status: **API Totalmente Implementada**

#### Happy Path (7 cenários)

| # | Nome | Descrição | Operações API |
|---|------|-----------|---------------|
| 01 | [`01_create_simple`](./cobranca/01_create_simple/) | Criação básica de cobrança | CreateCharge |
| 02 | [`02_create_with_txid`](./cobranca/02_create_with_txid/) | Criação com TxID customizado | CreateCharge (PUT) |
| 03 | [`03_get_charge`](./cobranca/03_get_charge/) | Consulta de cobrança por TxID | GetCharge |
| 04 | [`04_list_charges_pagination`](./cobranca/04_list_charges_pagination/) | Listagem com paginação e filtros | ListCharges |
| 05 | [`05_update_charge`](./cobranca/05_update_charge/) | Atualização de informações | UpdateCharge |
| 06 | [`06_cancel_charge`](./cobranca/06_cancel_charge/) | Cancelamento de cobrança | CancelCharge |
| 07 | [`07_complete_workflow`](./cobranca/07_complete_workflow/) | Fluxo completo de vida | Todas |

#### Casos de Erro (2 cenários)

| # | Nome | Descrição | Testa |
|---|------|-----------|-------|
| 08 | [`08_error_invalid_data`](./cobranca/08_error_invalid_data/) | Erros de validação | Validações client/server |
| 09 | [`09_error_not_found`](./cobranca/09_error_not_found/) | Erro 404 | Tratamento de erros |

#### Casos Avançados (1 cenário)

| # | Nome | Descrição | Recursos |
|---|------|-----------|----------|
| 10 | [`10_with_additional_info`](./cobranca/10_with_additional_info/) | Recursos avançados | InfoAdicionais, CNPJ |

### Pix Pagamento ⏳

Status: **API Não Implementada** (apenas stub)

Ver [`pagamento/README.md`](./pagamento/README.md) para mais informações.

### Pix Automático ⏳

Status: **API Não Implementada** (apenas stub)

Ver [`automatico/README.md`](./automatico/README.md) para mais informações.

## Estrutura de um Cenário

Cada cenário segue esta estrutura:

```
scenarios/cobranca/01_create_simple/
├── main.go       # Código executável do cenário
└── README.md     # Documentação detalhada
```

### Anatomia do main.go

```go
package main

import (
    "context"
    "fmt"
    "log"

    interpix "github.com/pericles-luz/inter-pix"
)

const (
    ScenarioName        = "01_create_simple"
    ScenarioDescription = "Criar uma cobrança Pix simples"
    ScenarioCategory    = "Happy Path"
)

func main() {
    printHeader()

    // Carrega cliente do .env automaticamente
    client, err := interpix.NewClientFromEnv()
    if err != nil {
        log.Fatalf("Erro ao criar cliente: %v", err)
    }
    defer client.Close()

    ctx := context.Background()

    if err := runScenario(ctx, client); err != nil {
        log.Fatalf("Cenário falhou: %v", err)
    }

    printFooter()
}

func runScenario(ctx context.Context, client *interpix.Client) error {
    // Implementação do cenário aqui
    return nil
}
```

### Anatomia do README.md

Cada README.md contém:

- **Descrição**: O que o cenário testa
- **Pré-requisitos**: Configurações necessárias
- **O Que Testa**: Lista de funcionalidades validadas
- **Comportamento Esperado**: Saída esperada e passos
- **Possíveis Erros**: Troubleshooting comum
- **Como Executar**: Comandos para rodar o cenário
- **Referência da API**: Links para documentação oficial
- **Cenários Relacionados**: Outros cenários relevantes

## Executando Cenários

### Modo Individual

Execute um cenário específico:

```bash
cd scenarios/cobranca/01_create_simple
go run main.go
```

### Modo Batch

Execute todos os cenários de uma categoria:

```bash
cd scenarios
./run_all_cobranca.sh
```

O script exibe um sumário ao final:

```
=====================================
SUMÁRIO DE EXECUÇÃO
=====================================
✓ Passou: 8
✗ Falhou: 2
Total: 10
=====================================
```

### Debugging

Para debugging detalhado, ative logs do SDK:

```bash
# No .env, adicione:
INTER_PIX_DEBUG=true

# Ou exporte antes de executar:
export INTER_PIX_DEBUG=true
go run main.go
```

## Dados de Teste

Os cenários usam dados fictícios seguros para sandbox:

- **CPF**: 12345678909 (aceito no sandbox)
- **CNPJ**: 12345678000195 (aceito no sandbox)
- **Valores**: R$ 10.00 a R$ 100.00 (pequenos valores)
- **Nomes**: "Usuário Teste", "João Silva" (claramente testes)
- **Expiração**: 3600 segundos (1 hora)

**⚠️ IMPORTANTE**: Estes cenários são exclusivos para o ambiente **SANDBOX**. Nunca execute em produção.

## Solução de Problemas

### Erro: "Erro ao criar cliente"

**Causa**: Arquivo `.env` não encontrado ou mal configurado.

**Solução**:
1. Verifique se `.env` existe no diretório raiz do projeto
2. Consulte [`SETUP.md`](./SETUP.md) para configuração correta
3. Valide as credenciais no portal do Banco Inter

### Erro: "Falha de autenticação"

**Causa**: Credenciais inválidas ou certificados incorretos.

**Solução**:
1. Verifique `INTER_PIX_CLIENT_ID` e `INTER_PIX_CLIENT_SECRET`
2. Confirme que os certificados estão no caminho correto
3. Verifique se está usando credenciais do sandbox

### Erro: "INTER_PIX_KEY não configurada"

**Causa**: Chave Pix não configurada no `.env`.

**Solução**:
1. Adicione `INTER_PIX_KEY=sua-chave` no `.env`
2. Use uma chave Pix válida cadastrada no ambiente sandbox
3. Pode ser CPF, CNPJ, email, telefone ou chave aleatória

### Erro: Rate Limit

**Causa**: Muitas requisições em pouco tempo.

**Solução**:
1. Aguarde alguns minutos antes de executar novamente
2. Use o script `run_all_cobranca.sh` que adiciona delays
3. Considere reduzir frequência de testes

Para mais troubleshooting, consulte [`SETUP.md`](./SETUP.md).

## Contribuindo com Novos Cenários

Ao adicionar novos cenários:

1. **Siga o template**: Use a estrutura padrão de `main.go` e `README.md`
2. **Nomeie adequadamente**: Use numeração sequencial e nomes descritivos
3. **Documente bem**: README.md deve explicar o que testa e por quê
4. **Teste no sandbox**: Valide que funciona antes de commitar
5. **Atualize este README**: Adicione o novo cenário na tabela apropriada
6. **Atualize scripts**: Se aplicável, adicione ao `run_all_*.sh`

## Referências

- [Documentação Oficial - Banco Inter Pix API](https://developers.inter.co/references/pix)
- [Portal do Desenvolvedor Inter](https://developers.inter.co/)
- [Repositório do SDK](https://github.com/pericles-luz/inter-pix)

## Licença

Este projeto segue a mesma licença do SDK Inter Pix.
