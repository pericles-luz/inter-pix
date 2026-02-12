# Cenário: Criar Cobrança Pix Simples

**Categoria**: Happy Path
**Operações API**: CreateCharge (POST)
**Complexidade**: Simples

## Descrição

Este cenário demonstra a criação básica de uma cobrança Pix com os campos mínimos obrigatórios. É o uso mais comum e direto da API de Pix Cobrança, onde o TxID é gerado automaticamente pelo Banco Inter.

## Pré-requisitos

1. Credenciais do Banco Inter sandbox configuradas em `.env`
2. Chave Pix ativa configurada no ambiente (`INTER_PIX_KEY`)
3. Acesso à API sandbox do Inter

Ver [`../../SETUP.md`](../../SETUP.md) para instruções detalhadas de configuração.

## O Que Este Cenário Testa

- ✅ Criação básica de cobrança via método POST
- ✅ Uso de campos mínimos obrigatórios
- ✅ Geração automática de TxID pela API
- ✅ Recebimento de Pix Copia e Cola
- ✅ Status inicial da cobrança (ATIVA)
- ✅ Configuração de expiração (1 hora)

## Comportamento Esperado

### Execução Bem-Sucedida

Quando executado com sucesso, este cenário deve:

1. **Criar cobrança** com campos mínimos:
   - Chave Pix (configurada no .env)
   - Valor: R$ 10.00
   - Devedor: CPF e nome fictícios
   - Expiração: 3600 segundos (1 hora)

2. **Receber resposta** da API com:
   - TxID gerado automaticamente (32 caracteres)
   - Status: ATIVA
   - Pix Copia e Cola (QR code em formato texto)
   - Location (URL da cobrança)
   - Data/hora de criação

3. **Exibir informações** formatadas no console

### Exemplo de Saída

```
=====================================
Cenário: 01_create_simple
Descrição: Criar uma cobrança Pix simples
Categoria: Happy Path
=====================================

Passo 1: Criar cobrança com campos mínimos obrigatórios...
✓ Cobrança criada com sucesso
  TxID: abc123def456ghi789jkl012mno345pq
  Status: ATIVA
  Valor: R$ 10.00
  Expira em: 3600 segundos
  Criação: 2024-01-15T10:30:00.000Z
  Pix Copia e Cola: 00020126580014br.gov.bcb.pix0136abc123...
  Location: https://pix.example.com/qr/v2/abc123...

✓ Cenário executado com sucesso!

Observações:
  • TxID foi gerado automaticamente pela API (POST)
  • Status inicial é ATIVA
  • Pix Copia e Cola está disponível para pagamento
  • Cobrança expira em 1 hora

=====================================
Cenário concluído!
=====================================
```

## Possíveis Erros

| Erro | Causa | Solução |
|------|-------|---------|
| `Erro ao criar cliente` | Arquivo `.env` faltando ou mal configurado | Ver [`../../SETUP.md`](../../SETUP.md) |
| `Falha de autenticação` | Credenciais inválidas | Verificar `INTER_PIX_CLIENT_ID` e `INTER_PIX_CLIENT_SECRET` |
| `INTER_PIX_KEY não configurada` | Chave Pix ausente no `.env` | Adicionar `INTER_PIX_KEY=sua-chave` |
| `Chave Pix inválida` | Chave não cadastrada ou formato incorreto | Verificar cadastro no portal do Inter |
| `Valor inválido` | Formato do valor incorreto | Deve ser string decimal (ex: "10.00") |

## Executando Este Cenário

### Do Diretório do Cenário

```bash
cd scenarios/cobranca/01_create_simple
go run main.go
```

### Do Diretório Raiz do Projeto

```bash
cd scenarios/cobranca/01_create_simple && go run main.go
```

## Campos Obrigatórios

Este cenário usa os seguintes campos obrigatórios:

| Campo | Tipo | Descrição | Exemplo |
|-------|------|-----------|---------|
| `Chave` | string | Chave Pix para receber o pagamento | CPF, email, telefone, etc. |
| `Valor.Original` | string | Valor da cobrança em reais | "10.00" |
| `Calendario.Expiracao` | int | Tempo de vida da cobrança (segundos) | 3600 |
| `Devedor.CPF` | string | CPF do devedor | "12345678909" |
| `Devedor.Nome` | string | Nome do devedor | "Usuario Teste" |
| `SolicitacaoPagador` | string | Mensagem para o pagador | "Pagamento de teste" |

## Campos Opcionais Não Utilizados

Este cenário intencionalmente **não** usa campos opcionais como:
- `TxID` (gerado automaticamente)
- `Devedor.CNPJ` (alternativa ao CPF)
- `InfoAdicionais` (informações extras)
- `Valor.Modalidade` (padrão: abatimento não permitido)

Para cenários com esses campos, veja:
- [`02_create_with_txid`](../02_create_with_txid/) - Criação com TxID customizado
- [`10_with_additional_info`](../10_with_additional_info/) - Campos opcionais avançados

## POST vs PUT

Este cenário usa o método **POST**, que:
- **Gera TxID automaticamente** (não é necessário fornecer)
- É mais simples e recomendado para a maioria dos casos
- Retorna erro se tentar criar cobrança com mesmo TxID

Para usar **PUT** (com TxID customizado), veja [`02_create_with_txid`](../02_create_with_txid/).

## Referência da API

- [Documentação Oficial - Criar Cobrança Imediata](https://developers.inter.co/references/pix#tag/Cobranca-Imediata/operation/PixCreateCharge)
- [Guia de Pix - Banco Inter](https://developers.inter.co/docs/pix)

## Cenários Relacionados

- [`02_create_with_txid`](../02_create_with_txid/) - Criação com TxID customizado (PUT)
- [`03_get_charge`](../03_get_charge/) - Consultar cobrança criada
- [`07_complete_workflow`](../07_complete_workflow/) - Fluxo completo (criar → consultar → atualizar → cancelar)
- [`10_with_additional_info`](../10_with_additional_info/) - Criação com campos avançados

## Próximos Passos

Após executar este cenário com sucesso:

1. ✅ Anote o TxID retornado
2. ✅ Execute [`03_get_charge`](../03_get_charge/) para consultar a cobrança
3. ✅ Teste o Pix Copia e Cola em um app de banco (sandbox)
4. ✅ Explore [`05_update_charge`](../05_update_charge/) para modificar a cobrança
5. ✅ Use [`06_cancel_charge`](../06_cancel_charge/) para cancelar

## Notas Técnicas

### Formato do TxID Gerado

O TxID gerado automaticamente pela API tem 32 caracteres e segue o padrão:
- Alfanumérico (a-z, A-Z, 0-9)
- 32 caracteres de comprimento
- Único para cada cobrança

### Formato do Pix Copia e Cola

O campo `PixCopiaECola` contém o payload EMV (QR Code Pix) que pode ser:
- Copiado e colado em aplicativos bancários
- Convertido em QR Code para escaneamento
- Usado por 1 hora (até expirar)

### Status da Cobrança

Após criação, a cobrança fica no status **ATIVA**, que significa:
- Pronta para receber pagamento
- Válida até expirar (3600 segundos = 1 hora)
- Pode ser atualizada ou cancelada

Possíveis status:
- `ATIVA` - Aguardando pagamento
- `CONCLUIDA` - Paga com sucesso
- `REMOVIDA_PELO_USUARIO_RECEBEDOR` - Cancelada
- `REMOVIDA_PELO_PSP` - Removida pelo sistema

## Troubleshooting

### Erro: "invalid character 'e' in literal true"

**Causa**: Problema no parsing do response JSON.

**Solução**: Verifique se a API está retornando JSON válido. Ative debug:
```bash
export INTER_PIX_DEBUG=true
go run main.go
```

### Erro: "x509: certificate signed by unknown authority"

**Causa**: Certificado SSL não confiável.

**Solução**: Verifique se está usando o certificado correto para sandbox.

### Timeout na Requisição

**Causa**: API demorou muito para responder.

**Solução**:
1. Verifique conectividade com a API sandbox
2. Tente novamente após alguns minutos
3. Verifique status da API: https://status.bancointer.com.br/
