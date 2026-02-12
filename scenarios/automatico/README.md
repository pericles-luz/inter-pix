# Cenários - Pix Automático

**Status**: 🚧 **API Não Implementada**

## Sobre

Os cenários de teste para **Pix Automático** ainda não estão disponíveis porque a API de Pix Automático não foi implementada no SDK.

## API de Pix Automático

A API de Pix Automático permite configurar pagamentos recorrentes e automáticos via Pix, incluindo:

- **Criação de Cobrança Automática**: Configurar pagamentos recorrentes
- **Gerenciamento de Recorrência**: Atualizar ou cancelar cobranças automáticas
- **Consulta de Status**: Verificar status de cobranças recorrentes
- **Histórico**: Listar pagamentos automáticos realizados

## Documentação Oficial

Para mais informações sobre a API de Pix Automático do Banco Inter:

- [Documentação - Pix Automático](https://developers.inter.co/references/pix#tag/Pix-Automatico)
- [Portal do Desenvolvedor](https://developers.inter.co/)

## Quando Estará Disponível?

Os cenários de Pix Automático serão implementados após:

1. ✅ Implementação da API de Pix Automático no SDK
2. ✅ Testes da integração com o sandbox
3. ✅ Criação dos cenários seguindo o mesmo padrão de Cobrança

## Cenários Planejados

Quando implementados, os cenários incluirão:

### Happy Path
- `01_create_automatic_charge` - Criar cobrança automática
- `02_get_automatic_charge` - Consultar cobrança automática
- `03_update_automatic_charge` - Atualizar configuração
- `04_cancel_automatic_charge` - Cancelar recorrência
- `05_list_automatic_charges` - Listar cobranças automáticas

### Casos de Erro
- `06_error_invalid_frequency` - Frequência inválida
- `07_error_expired_automatic_charge` - Cobrança expirada
- `08_error_not_found` - Cobrança não encontrada

### Workflow Completo
- `09_complete_automatic_workflow` - Fluxo completo de cobrança automática

## Diferença entre Cobrança e Pix Automático

| Aspecto | Cobrança | Pix Automático |
|---------|----------|----------------|
| **Tipo** | Única | Recorrente |
| **Pagamento** | Manual pelo pagador | Automático após aceite |
| **Uso** | Vendas pontuais | Assinaturas, mensalidades |
| **Aceite** | QR Code | Aceite prévio do pagador |
| **Cancelamento** | Simples | Requer gestão de recorrência |

## Contribuindo

Se você deseja contribuir com a implementação da API de Pix Automático:

1. Consulte a documentação oficial do Banco Inter
2. Siga os padrões de código existentes no SDK
3. Implemente testes unitários
4. Crie cenários de teste seguindo o template de Cobrança
5. Abra um Pull Request

## Contato

Para dúvidas ou sugestões sobre a implementação:

- Abra uma issue no repositório do projeto
- Consulte a documentação em [`../README.md`](../README.md)
