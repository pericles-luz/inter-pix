# Cenários - Pix Pagamento

**Status**: 🚧 **API Não Implementada**

## Sobre

Os cenários de teste para **Pix Pagamento** ainda não estão disponíveis porque a API de Pagamento não foi implementada no SDK.

## API de Pix Pagamento

A API de Pix Pagamento permite realizar transferências diretas via Pix, incluindo:

- **Pagamento por Chave**: Transferir para CPF, CNPJ, email, telefone ou chave aleatória
- **Pagamento por QR Code**: Ler e pagar QR Codes Pix
- **Pagamento por Dados Bancários**: Transferir usando agência e conta
- **Consulta de Pagamentos**: Verificar status e histórico de pagamentos realizados

## Documentação Oficial

Para mais informações sobre a API de Pix Pagamento do Banco Inter:

- [Documentação - Pix Pagamento](https://developers.inter.co/references/pix#tag/Pagamento)
- [Portal do Desenvolvedor](https://developers.inter.co/)

## Quando Estará Disponível?

Os cenários de Pix Pagamento serão implementados após:

1. ✅ Implementação da API de Pagamento no SDK
2. ✅ Testes da integração com o sandbox
3. ✅ Criação dos cenários seguindo o mesmo padrão de Cobrança

## Cenários Planejados

Quando implementados, os cenários incluirão:

### Happy Path
- `01_payment_by_key` - Pagamento por chave Pix
- `02_payment_by_qrcode` - Pagamento por QR Code
- `03_payment_by_bank_data` - Pagamento por dados bancários
- `04_get_payment` - Consultar pagamento realizado
- `05_list_payments` - Listar histórico de pagamentos

### Casos de Erro
- `06_error_insufficient_balance` - Erro de saldo insuficiente
- `07_error_invalid_key` - Chave Pix inválida
- `08_error_timeout` - Timeout de pagamento

### Workflow Completo
- `09_complete_payment_workflow` - Fluxo completo de pagamento

## Contribuindo

Se você deseja contribuir com a implementação da API de Pagamento:

1. Consulte a documentação oficial do Banco Inter
2. Siga os padrões de código existentes no SDK
3. Implemente testes unitários
4. Crie cenários de teste seguindo o template de Cobrança
5. Abra um Pull Request

## Contato

Para dúvidas ou sugestões sobre a implementação:

- Abra uma issue no repositório do projeto
- Consulte a documentação em [`../README.md`](../README.md)
