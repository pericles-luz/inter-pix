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
	ScenarioName        = "05_update_charge"
	ScenarioDescription = "Atualizar informações de uma cobrança"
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
	fmt.Println("Passo 1: Criar uma cobrança para atualizar...")

	pixKey := os.Getenv("INTER_PIX_KEY")
	if pixKey == "" {
		return fmt.Errorf("INTER_PIX_KEY não configurada no .env")
	}

	// Cria cobrança inicial
	createReq := &cobranca.CreateChargeRequest{
		Calendario: cobranca.Calendario{
			Expiracao: 3600,
		},
		Devedor: &cobranca.Devedor{
			CPF:  "12345678909",
			Nome: "Usuario Original",
		},
		Valor: cobranca.Valor{
			Original: "50.00",
		},
		Chave:              pixKey,
		SolicitacaoPagador: "Mensagem original",
	}

	createdCharge, err := client.Cobranca.CreateCharge(ctx, createReq)
	if err != nil {
		return fmt.Errorf("erro ao criar cobrança: %w", err)
	}

	fmt.Printf("✓ Cobrança criada\n")
	fmt.Printf("  TxID: %s\n", createdCharge.TxID)
	fmt.Printf("  Status: %s\n", createdCharge.Status)
	fmt.Printf("  Revisão: %d\n", createdCharge.Revisao)
	fmt.Println()

	fmt.Println("Estado inicial:")
	fmt.Printf("  Devedor: %s (CPF: %s)\n", createdCharge.Devedor.Nome, createdCharge.Devedor.CPF)
	fmt.Printf("  Valor: R$ %s\n", createdCharge.Valor.Original)
	fmt.Printf("  Mensagem: %s\n", createdCharge.SolicitacaoPagador)
	fmt.Println()

	// Passo 2: Atualizar a cobrança
	fmt.Println("Passo 2: Atualizar informações da cobrança...")

	novaMensagem := "Mensagem atualizada - Novo texto para pagador"
	updateReq := &cobranca.UpdateChargeRequest{
		Devedor: &cobranca.Devedor{
			CPF:  "98765432100",
			Nome: "Usuario Atualizado",
		},
		SolicitacaoPagador: &novaMensagem,
	}

	updatedCharge, err := client.Cobranca.UpdateCharge(ctx, createdCharge.TxID, updateReq)
	if err != nil {
		return fmt.Errorf("erro ao atualizar cobrança: %w", err)
	}

	fmt.Printf("✓ Cobrança atualizada com sucesso\n")
	fmt.Printf("  TxID: %s\n", updatedCharge.TxID)
	fmt.Printf("  Status: %s (mantido)\n", updatedCharge.Status)
	fmt.Printf("  Revisão: %d (incrementado)\n", updatedCharge.Revisao)
	fmt.Println()

	fmt.Println("Estado após atualização:")
	fmt.Printf("  Devedor: %s (CPF: %s)\n", updatedCharge.Devedor.Nome, updatedCharge.Devedor.CPF)
	fmt.Printf("  Valor: R$ %s (mantido)\n", updatedCharge.Valor.Original)
	fmt.Printf("  Mensagem: %s\n", updatedCharge.SolicitacaoPagador)
	fmt.Println()

	// Passo 3: Verificar mudanças
	fmt.Println("Passo 3: Verificar mudanças aplicadas...")

	verifyCharge, err := client.Cobranca.GetCharge(ctx, createdCharge.TxID)
	if err != nil {
		return fmt.Errorf("erro ao verificar cobrança: %w", err)
	}

	fmt.Println("✓ Verificação realizada")
	fmt.Println()

	fmt.Println("Comparação:")
	fmt.Println("─────────────────────────────────────")
	fmt.Printf("  Nome devedor:\n")
	fmt.Printf("    Antes: %s\n", createdCharge.Devedor.Nome)
	fmt.Printf("    Depois: %s\n", verifyCharge.Devedor.Nome)
	fmt.Println()
	fmt.Printf("  CPF devedor:\n")
	fmt.Printf("    Antes: %s\n", createdCharge.Devedor.CPF)
	fmt.Printf("    Depois: %s\n", verifyCharge.Devedor.CPF)
	fmt.Println()
	fmt.Printf("  Mensagem:\n")
	fmt.Printf("    Antes: %s\n", createdCharge.SolicitacaoPagador)
	fmt.Printf("    Depois: %s\n", verifyCharge.SolicitacaoPagador)
	fmt.Println()
	fmt.Printf("  Revisão:\n")
	fmt.Printf("    Antes: %d\n", createdCharge.Revisao)
	fmt.Printf("    Depois: %d\n", verifyCharge.Revisao)
	fmt.Println()

	fmt.Println("✓ Cenário executado com sucesso!")
	fmt.Println()
	fmt.Println("Observações:")
	fmt.Println("  • UpdateCharge modifica campos permitidos")
	fmt.Println("  • Revisão é incrementada a cada atualização")
	fmt.Println("  • TxID e Status permanecem inalterados")
	fmt.Println("  • Valor não pode ser alterado após criação")
	fmt.Println("  • Apenas cobranças ATIVAS podem ser atualizadas")

	return nil
}

func printFooter() {
	fmt.Println()
	fmt.Println("=====================================")
	fmt.Println("Cenário concluído!")
	fmt.Println("=====================================")
}
