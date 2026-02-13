package main

import (
	"context"
	"fmt"
	"log"
	"os"

	interpix "github.com/pericles-luz/inter-pix"
	"github.com/pericles-luz/inter-pix/pix/cobranca"
)

const (
	ScenarioName        = "01_create_simple"
	ScenarioDescription = "Criar uma cobrança Pix simples"
	ScenarioCategory    = "Happy Path"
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
	fmt.Println("Passo 1: Criar cobrança com campos mínimos obrigatórios...")

	pixKey := os.Getenv("INTER_PIX_KEY")
	if pixKey == "" {
		return fmt.Errorf("INTER_PIX_KEY não configurada no .env")
	}

	req := &cobranca.CreateChargeRequest{
		Calendario: cobranca.Calendario{
			Expiracao: 3600, // 1 hora
		},
		Devedor: &cobranca.Devedor{
			CPF:  "12345678909",
			Nome: "Usuario Teste",
		},
		Valor: cobranca.Valor{
			Original: "10.00",
		},
		Chave:              pixKey,
		SolicitacaoPagador: "Pagamento de teste - Cenario 01",
	}

	charge, err := client.Cobranca.CreateCharge(ctx, req)
	if err != nil {
		return fmt.Errorf("erro ao criar cobrança: %w", err)
	}

	fmt.Printf("✓ Cobrança criada com sucesso\n")
	fmt.Printf("  TxID: %s\n", charge.TxID)
	fmt.Printf("  Status: %s\n", charge.Status)
	fmt.Printf("  Valor: R$ %s\n", charge.Valor.Original)
	fmt.Printf("  Expira em: %d segundos\n", charge.Calendario.Expiracao)
	fmt.Printf("  Criação: %s\n", charge.Calendario.Criacao)
	if charge.PixCopiaECola != "" {
		fmt.Printf("  Pix Copia e Cola: %s\n", charge.PixCopiaECola[:50]+"...")
	}
	if charge.Location != "" {
		fmt.Printf("  Location: %s\n", charge.Location)
	}
	fmt.Println()

	fmt.Println("✓ Cenário executado com sucesso!")
	fmt.Println()
	fmt.Println("Observações:")
	fmt.Println("  • TxID foi gerado automaticamente pela API (POST)")
	fmt.Println("  • Status inicial é ATIVA")
	fmt.Println("  • Pix Copia e Cola está disponível para pagamento")
	fmt.Println("  • Cobrança expira em 1 hora")

	return nil
}

func printFooter() {
	fmt.Println()
	fmt.Println("=====================================")
	fmt.Println("Cenário concluído!")
	fmt.Println("=====================================")
}
