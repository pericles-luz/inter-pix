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
	ScenarioName        = "03_get_charge"
	ScenarioDescription = "Consultar uma cobrança Pix por TxID"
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
	fmt.Println("Passo 1: Criar uma cobrança para consultar...")

	pixKey := os.Getenv("INTER_PIX_KEY")
	if pixKey == "" {
		return fmt.Errorf("INTER_PIX_KEY não configurada no .env")
	}

	// Cria uma cobrança primeiro
	createReq := &cobranca.CreateChargeRequest{
		Calendario: cobranca.Calendario{
			Expiracao: 3600,
		},
		Devedor: &cobranca.Devedor{
			CPF:  "12345678909",
			Nome: "Usuario Teste GetCharge",
		},
		Valor: cobranca.Valor{
			Original: "25.00",
		},
		Chave:              pixKey,
		SolicitacaoPagador: "Pagamento de teste - Cenario 03",
	}

	createdCharge, err := client.Cobranca.CreateCharge(ctx, createReq)
	if err != nil {
		return fmt.Errorf("erro ao criar cobrança: %w", err)
	}

	fmt.Printf("✓ Cobrança criada\n")
	fmt.Printf("  TxID: %s\n", createdCharge.TxID)
	fmt.Println()

	// Agora consulta a cobrança criada
	fmt.Println("Passo 2: Consultar a cobrança por TxID...")

	charge, err := client.Cobranca.GetCharge(ctx, createdCharge.TxID)
	if err != nil {
		return fmt.Errorf("erro ao consultar cobrança: %w", err)
	}

	fmt.Printf("✓ Cobrança consultada com sucesso\n")
	fmt.Println()

	// Exibe todos os detalhes
	fmt.Println("Detalhes da Cobrança:")
	fmt.Println("─────────────────────────────────────")
	fmt.Printf("  TxID: %s\n", charge.TxID)
	fmt.Printf("  Status: %s\n", charge.Status)
	fmt.Printf("  Revisão: %d\n", charge.Revisao)
	fmt.Println()

	fmt.Println("Calendário:")
	fmt.Printf("  Criação: %s\n", charge.Calendario.Criacao)
	fmt.Printf("  Expira em: %d segundos\n", charge.Calendario.Expiracao)
	fmt.Println()

	fmt.Println("Devedor:")
	if charge.Devedor != nil {
		if charge.Devedor.CPF != "" {
			fmt.Printf("  CPF: %s\n", charge.Devedor.CPF)
		}
		if charge.Devedor.CNPJ != "" {
			fmt.Printf("  CNPJ: %s\n", charge.Devedor.CNPJ)
		}
		fmt.Printf("  Nome: %s\n", charge.Devedor.Nome)
	}
	fmt.Println()

	fmt.Println("Valor:")
	fmt.Printf("  Original: R$ %s\n", charge.Valor.Original)
	fmt.Println()

	fmt.Println("Chave Pix:")
	fmt.Printf("  %s\n", charge.Chave)
	fmt.Println()

	if charge.SolicitacaoPagador != "" {
		fmt.Println("Solicitação ao Pagador:")
		fmt.Printf("  %s\n", charge.SolicitacaoPagador)
		fmt.Println()
	}

	if charge.PixCopiaECola != "" {
		fmt.Println("Pix Copia e Cola:")
		fmt.Printf("  %s...\n", charge.PixCopiaECola[:60])
		fmt.Println()
	}

	if charge.Location != "" {
		fmt.Println("Location:")
		fmt.Printf("  %s\n", charge.Location)
		fmt.Println()
	}

	fmt.Println("✓ Cenário executado com sucesso!")
	fmt.Println()
	fmt.Println("Observações:")
	fmt.Println("  • GetCharge retorna todos os detalhes da cobrança")
	fmt.Println("  • Pode ser usado para verificar status de pagamento")
	fmt.Println("  • Revisão indica número de atualizações (0 = original)")
	fmt.Println("  • Todos os campos da criação estão disponíveis")

	return nil
}

func printFooter() {
	fmt.Println()
	fmt.Println("=====================================")
	fmt.Println("Cenário concluído!")
	fmt.Println("=====================================")
}
