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
	ScenarioName        = "06_cancel_charge"
	ScenarioDescription = "Cancelar uma cobrança Pix ativa"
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
	fmt.Println("Passo 1: Criar uma cobrança para cancelar...")

	pixKey := os.Getenv("INTER_PIX_KEY")
	if pixKey == "" {
		return fmt.Errorf("INTER_PIX_KEY não configurada no .env")
	}

	// Cria cobrança para cancelar
	createReq := &cobranca.CreateChargeRequest{
		Calendario: cobranca.Calendario{
			Expiracao: 3600,
		},
		Devedor: &cobranca.Devedor{
			CPF:  "12345678909",
			Nome: "Usuario Teste Cancelamento",
		},
		Valor: cobranca.Valor{
			Original: "15.00",
		},
		Chave:              pixKey,
		SolicitacaoPagador: "Cobrança para teste de cancelamento",
	}

	createdCharge, err := client.Cobranca.CreateCharge(ctx, createReq)
	if err != nil {
		return fmt.Errorf("erro ao criar cobrança: %w", err)
	}

	fmt.Printf("✓ Cobrança criada\n")
	fmt.Printf("  TxID: %s\n", createdCharge.TxID)
	fmt.Printf("  Status inicial: %s\n", createdCharge.Status)
	fmt.Printf("  Valor: R$ %s\n", createdCharge.Valor.Original)
	if createdCharge.PixCopiaECola != "" {
		fmt.Printf("  Pix Copia e Cola: %s...\n", createdCharge.PixCopiaECola[:50])
	}
	fmt.Println()

	// Verificar que cobrança está ativa
	if createdCharge.Status != "ATIVA" {
		return fmt.Errorf("cobrança criada não está ATIVA (status: %s)", createdCharge.Status)
	}

	fmt.Println("Passo 2: Cancelar a cobrança...")

	err = client.Cobranca.CancelCharge(ctx, createdCharge.TxID)
	if err != nil {
		return fmt.Errorf("erro ao cancelar cobrança: %w", err)
	}

	fmt.Printf("✓ Cobrança cancelada com sucesso\n")
	fmt.Println()

	// Passo 3: Verificar mudança de status
	fmt.Println("Passo 3: Verificar status após cancelamento...")

	verifyCharge, err := client.Cobranca.GetCharge(ctx, createdCharge.TxID)
	if err != nil {
		return fmt.Errorf("erro ao verificar cobrança: %w", err)
	}

	fmt.Printf("✓ Cobrança consultada\n")
	fmt.Println()

	fmt.Println("Comparação de status:")
	fmt.Println("─────────────────────────────────────")
	fmt.Printf("  Status antes:  %s\n", createdCharge.Status)
	fmt.Printf("  Status depois: %s\n", verifyCharge.Status)
	fmt.Println()

	if verifyCharge.Status == "REMOVIDA_PELO_USUARIO_RECEBEDOR" {
		fmt.Println("✓ Status mudou corretamente para REMOVIDA_PELO_USUARIO_RECEBEDOR")
	} else {
		fmt.Printf("⚠ Status não mudou como esperado (atual: %s)\n", verifyCharge.Status)
	}
	fmt.Println()

	fmt.Println("Consequências do cancelamento:")
	fmt.Println("─────────────────────────────────────")
	fmt.Println("  • Cobrança não pode mais receber pagamento")
	fmt.Println("  • Pix Copia e Cola torna-se inválido")
	fmt.Println("  • QR Code não funciona mais")
	fmt.Println("  • Cobrança permanece consultável (GetCharge)")
	fmt.Println("  • Não pode ser reativada (criar nova cobrança)")
	fmt.Println("  • Status permanece como REMOVIDA_PELO_USUARIO_RECEBEDOR")
	fmt.Println()

	fmt.Println("✓ Cenário executado com sucesso!")
	fmt.Println()
	fmt.Println("Observações:")
	fmt.Println("  • CancelCharge é irreversível")
	fmt.Println("  • Apenas cobranças ATIVAS podem ser canceladas")
	fmt.Println("  • Use quando cliente desistir do pagamento")
	fmt.Println("  • Cobrança cancelada libera o TxID para reuso (se foi customizado)")

	return nil
}

func printFooter() {
	fmt.Println()
	fmt.Println("=====================================")
	fmt.Println("Cenário concluído!")
	fmt.Println("=====================================")
}
