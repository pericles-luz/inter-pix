package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	interpix "github.com/pericles-luz/inter-pix"
)

const (
	ScenarioName        = "09_error_not_found"
	ScenarioDescription = "Tratamento de erro 404 - Cobrança não encontrada"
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
}

func runScenario(ctx context.Context, client *interpix.Client) error {
	fmt.Println("Passo 1: Tentar consultar cobrança com TxID inexistente...")

	// TxID fictício (32 caracteres, formato válido mas não existe)
	fakeTxID := "00000000000000000000000000000000"

	fmt.Printf("  TxID fictício: %s\n", fakeTxID)
	fmt.Println()

	_, err := client.Cobranca.GetCharge(ctx, fakeTxID)

	if err != nil {
		fmt.Printf("⚠ Erro esperado recebido: %v\n", err)
		fmt.Println()

		// Analisa o tipo de erro
		fmt.Println("Análise do erro:")
		fmt.Println("─────────────────────────────────────")

		errMsg := err.Error()

		// Verifica se é erro 404
		if strings.Contains(errMsg, "404") || strings.Contains(strings.ToLower(errMsg), "not found") {
			fmt.Println("✓ Tipo: Erro 404 Not Found")
			fmt.Println("✓ Significado: Cobrança não existe no sistema")
			fmt.Println("✓ Ação: TxID inválido ou cobrança já removida")
		} else {
			fmt.Printf("⚠ Tipo de erro diferente: %s\n", errMsg)
		}

		fmt.Println()
		fmt.Println("✓ Erro foi tratado corretamente!")
		fmt.Println()
		fmt.Println("Observações:")
		fmt.Println("  • Sempre valide erros ao consultar cobranças")
		fmt.Println("  • Erro 404 indica que TxID não existe")
		fmt.Println("  • Cobrança pode ter sido removida ou nunca existiu")
		fmt.Println("  • Tratamento gracioso evita crashes da aplicação")

		return nil // Erro é esperado, retorna sucesso
	}

	// Se chegou aqui, não recebeu erro (inesperado)
	return fmt.Errorf("esperava erro 404 mas requisição foi bem-sucedida (TxID fictício existe?)")
}

func printFooter() {
	fmt.Println()
	fmt.Println("=====================================")
	fmt.Println("Cenário concluído!")
	fmt.Println("=====================================")
}
