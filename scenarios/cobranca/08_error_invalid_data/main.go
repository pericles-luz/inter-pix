package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	interpix "github.com/pericles-luz/inter-pix"
	"github.com/pericles-luz/inter-pix/pix/cobranca"
)

const (
	ScenarioName        = "08_error_invalid_data"
	ScenarioDescription = "Testar validações e erros de dados inválidos"
	ScenarioCategory    = "Erro"
)

func main() {
	printHeader()

	// Carrega cliente do .env
	client, err := interpix.NewClientFromEnv("../../../.env")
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

func printHeader() {
	fmt.Println("=====================================")
	fmt.Printf("Cenário: %s\n", ScenarioName)
	fmt.Printf("Descrição: %s\n", ScenarioDescription)
	fmt.Printf("Categoria: %s\n", ScenarioCategory)
	fmt.Println("=====================================")
	fmt.Println()
	fmt.Println("Este cenário testa validações e demonstra")
	fmt.Println("como a API responde a dados inválidos.")
	fmt.Println()
	fmt.Println("IMPORTANTE: Erros são ESPERADOS neste cenário!")
	fmt.Println()
}

func runScenario(ctx context.Context, client *interpix.Client) error {
	errorsFound := 0
	testsRun := 0

	// ==================================================
	// Teste 1: Chave Pix faltando
	// ==================================================
	fmt.Println("Teste 1: Chave Pix faltando (campo obrigatório)")
	fmt.Println("────────────────────────────────────────────────")
	testsRun++

	req1 := &cobranca.CreateChargeRequest{
		Calendario: cobranca.Calendario{
			Expiracao: 3600,
		},
		Devedor: &cobranca.Devedor{
			CPF:  "12345678909",
			Nome: "Usuario Teste",
		},
		Valor: cobranca.Valor{
			Original: "10.00",
		},
		// Chave faltando propositalmente
		SolicitacaoPagador: "Teste sem chave",
	}

	_, err := client.Cobranca.CreateCharge(ctx, req1)
	if err != nil {
		fmt.Printf("⚠ Erro esperado: %v\n", err)
		fmt.Println("✓ Validação funcionou: Chave Pix é obrigatória")
		errorsFound++
	} else {
		fmt.Println("✗ Inesperado: Deveria ter dado erro")
	}
	fmt.Println()

	// ==================================================
	// Teste 2: Valor vazio ou inválido
	// ==================================================
	fmt.Println("Teste 2: Valor vazio (campo obrigatório)")
	fmt.Println("────────────────────────────────────────────────")
	testsRun++

	req2 := &cobranca.CreateChargeRequest{
		Calendario: cobranca.Calendario{
			Expiracao: 3600,
		},
		Devedor: &cobranca.Devedor{
			CPF:  "12345678909",
			Nome: "Usuario Teste",
		},
		Valor: cobranca.Valor{
			Original: "", // Vazio propositalmente
		},
		Chave:              "test-key",
		SolicitacaoPagador: "Teste sem valor",
	}

	_, err = client.Cobranca.CreateCharge(ctx, req2)
	if err != nil {
		fmt.Printf("⚠ Erro esperado: %v\n", err)
		fmt.Println("✓ Validação funcionou: Valor é obrigatório")
		errorsFound++
	} else {
		fmt.Println("✗ Inesperado: Deveria ter dado erro")
	}
	fmt.Println()

	// ==================================================
	// Teste 3: CPF e CNPJ simultâneos
	// ==================================================
	fmt.Println("Teste 3: CPF e CNPJ fornecidos juntos (inválido)")
	fmt.Println("────────────────────────────────────────────────")
	testsRun++

	req3 := &cobranca.CreateChargeRequest{
		Calendario: cobranca.Calendario{
			Expiracao: 3600,
		},
		Devedor: &cobranca.Devedor{
			CPF:  "12345678909",    // Ambos fornecidos
			CNPJ: "12345678000195", // Não permitido
			Nome: "Usuario Teste",
		},
		Valor: cobranca.Valor{
			Original: "10.00",
		},
		Chave:              "test-key",
		SolicitacaoPagador: "Teste CPF e CNPJ juntos",
	}

	_, err = client.Cobranca.CreateCharge(ctx, req3)
	if err != nil {
		fmt.Printf("⚠ Erro esperado: %v\n", err)
		fmt.Println("✓ Validação funcionou: CPF e CNPJ são mutuamente exclusivos")
		errorsFound++
	} else {
		fmt.Println("✗ Inesperado: Deveria ter dado erro")
	}
	fmt.Println()

	// ==================================================
	// Teste 4: Expiração negativa ou zero
	// ==================================================
	fmt.Println("Teste 4: Expiração negativa (inválida)")
	fmt.Println("────────────────────────────────────────────────")
	testsRun++

	req4 := &cobranca.CreateChargeRequest{
		Calendario: cobranca.Calendario{
			Expiracao: -100, // Negativa propositalmente
		},
		Devedor: &cobranca.Devedor{
			CPF:  "12345678909",
			Nome: "Usuario Teste",
		},
		Valor: cobranca.Valor{
			Original: "10.00",
		},
		Chave:              "test-key",
		SolicitacaoPagador: "Teste expiracao negativa",
	}

	_, err = client.Cobranca.CreateCharge(ctx, req4)
	if err != nil {
		fmt.Printf("⚠ Erro esperado: %v\n", err)
		fmt.Println("✓ Validação funcionou: Expiração deve ser positiva")
		errorsFound++
	} else {
		fmt.Println("✗ Inesperado: Deveria ter dado erro")
	}
	fmt.Println()

	// ==================================================
	// Teste 5: TxID com formato inválido
	// ==================================================
	fmt.Println("Teste 5: TxID com formato inválido")
	fmt.Println("────────────────────────────────────────────────")
	testsRun++

	req5 := &cobranca.CreateChargeRequest{
		TxID: "INVALID@TXID#WITH$SPECIAL%CHARS", // Caracteres especiais
		Calendario: cobranca.Calendario{
			Expiracao: 3600,
		},
		Devedor: &cobranca.Devedor{
			CPF:  "12345678909",
			Nome: "Usuario Teste",
		},
		Valor: cobranca.Valor{
			Original: "10.00",
		},
		Chave:              "test-key",
		SolicitacaoPagador: "Teste TxID invalido",
	}

	_, err = client.Cobranca.CreateCharge(ctx, req5)
	if err != nil {
		fmt.Printf("⚠ Erro esperado: %v\n", err)

		errMsg := strings.ToLower(err.Error())
		if strings.Contains(errMsg, "txid") || strings.Contains(errMsg, "400") {
			fmt.Println("✓ Validação funcionou: TxID tem formato inválido")
			errorsFound++
		} else {
			fmt.Println("⚠ Erro ocorreu, mas motivo pode ser diferente")
		}
	} else {
		fmt.Println("✗ Inesperado: Deveria ter dado erro")
	}
	fmt.Println()

	// ==================================================
	// Resumo
	// ==================================================
	fmt.Println("════════════════════════════════════════════════")
	fmt.Println("RESUMO DOS TESTES")
	fmt.Println("════════════════════════════════════════════════")
	fmt.Println()
	fmt.Printf("Total de testes executados: %d\n", testsRun)
	fmt.Printf("Erros de validação detectados: %d\n", errorsFound)
	fmt.Println()

	if errorsFound >= 4 {
		fmt.Println("✓ Cenário executado com sucesso!")
		fmt.Println()
		fmt.Println("Validações testadas:")
		fmt.Println("  ✓ Campos obrigatórios (Chave, Valor)")
		fmt.Println("  ✓ Exclusividade CPF/CNPJ")
		fmt.Println("  ✓ Valores numéricos válidos (Expiração)")
		fmt.Println("  ✓ Formato de campos (TxID)")
		fmt.Println()
		fmt.Println("Observações:")
		fmt.Println("  • API valida dados antes de processar")
		fmt.Println("  • Erros retornam mensagens descritivas")
		fmt.Println("  • Validações client-side podem prevenir erros")
		fmt.Println("  • Sempre trate erros de validação na aplicação")
	} else {
		return fmt.Errorf("menos erros detectados que esperado (%d/%d)", errorsFound, 4)
	}

	return nil
}

func printFooter() {
	fmt.Println()
	fmt.Println("=====================================")
	fmt.Println("Cenário concluído!")
	fmt.Println("=====================================")
}
