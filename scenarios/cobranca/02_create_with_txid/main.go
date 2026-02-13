package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	interpix "github.com/pericles-luz/inter-pix"
	"github.com/pericles-luz/inter-pix/pix/cobranca"
)

const (
	ScenarioName        = "02_create_with_txid"
	ScenarioDescription = "Criar cobrança com TxID customizado (PUT)"
	ScenarioCategory    = "Edge Case"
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
	fmt.Println("Diferença POST vs PUT:")
	fmt.Println("  POST (sem TxID) → API gera TxID automaticamente")
	fmt.Println("  PUT (com TxID)  → Você define o TxID customizado")
	fmt.Println()
}

func runScenario(ctx context.Context, client *interpix.Client) error {
	pixKey := os.Getenv("INTER_PIX_KEY")
	if pixKey == "" {
		return fmt.Errorf("INTER_PIX_KEY não configurada no .env")
	}

	// ==================================================
	// Cenário 1: POST sem TxID (gerado automaticamente)
	// ==================================================
	fmt.Println("Cenário 1: POST sem TxID (comportamento padrão)")
	fmt.Println("────────────────────────────────────────────────")

	req1 := &cobranca.CreateChargeRequest{
		Calendario: cobranca.Calendario{
			Expiracao: 3600,
		},
		Devedor: &cobranca.Devedor{
			CPF:  "12345678909",
			Nome: "Usuario Teste POST",
		},
		Valor: cobranca.Valor{
			Original: "20.00",
		},
		Chave:              pixKey,
		SolicitacaoPagador: "Teste POST - TxID gerado",
	}

	charge1, err := client.Cobranca.CreateCharge(ctx, req1)
	if err != nil {
		return fmt.Errorf("erro no POST: %w", err)
	}

	fmt.Printf("✓ POST bem-sucedido\n")
	fmt.Printf("  TxID gerado: %s\n", charge1.TxID)
	fmt.Printf("  Comprimento: %d caracteres\n", len(charge1.TxID))
	fmt.Printf("  Status: %s\n", charge1.Status)
	fmt.Println()

	// ==================================================
	// Cenário 2: PUT com TxID customizado
	// ==================================================
	fmt.Println("Cenário 2: PUT com TxID customizado")
	fmt.Println("────────────────────────────────────────────────")

	// Gera TxID customizado (32 caracteres alfanuméricos)
	customTxID := generateCustomTxID()

	fmt.Printf("TxID customizado gerado: %s\n", customTxID)
	fmt.Printf("Comprimento: %d caracteres\n", len(customTxID))
	fmt.Println()

	req2 := &cobranca.CreateChargeRequest{
		TxID: customTxID, // Define TxID customizado
		Calendario: cobranca.Calendario{
			Expiracao: 3600,
		},
		Devedor: &cobranca.Devedor{
			CPF:  "12345678909",
			Nome: "Usuario Teste PUT",
		},
		Valor: cobranca.Valor{
			Original: "30.00",
		},
		Chave:              pixKey,
		SolicitacaoPagador: "Teste PUT - TxID customizado",
	}

	charge2, err := client.Cobranca.CreateCharge(ctx, req2)
	if err != nil {
		return fmt.Errorf("erro no PUT: %w", err)
	}

	fmt.Printf("✓ PUT bem-sucedido\n")
	fmt.Printf("  TxID usado: %s\n", charge2.TxID)
	fmt.Printf("  Status: %s\n", charge2.Status)
	fmt.Println()

	// Verifica se TxID foi preservado
	if charge2.TxID == customTxID {
		fmt.Println("✓ TxID customizado foi preservado corretamente")
	} else {
		fmt.Printf("⚠ TxID retornado difere do enviado\n")
		fmt.Printf("  Enviado:  %s\n", customTxID)
		fmt.Printf("  Retornou: %s\n", charge2.TxID)
	}
	fmt.Println()

	// ==================================================
	// Cenário 3: Idempotência - Tentar criar novamente
	// ==================================================
	fmt.Println("Cenário 3: Idempotência - Reenviar mesmo TxID")
	fmt.Println("────────────────────────────────────────────────")

	fmt.Println("Tentando criar cobrança com TxID já existente...")

	_, err = client.Cobranca.CreateCharge(ctx, req2)

	if err != nil {
		fmt.Printf("⚠ Erro esperado: %v\n", err)
		fmt.Println()
		fmt.Println("✓ Comportamento correto: TxID duplicado não é permitido")
	} else {
		fmt.Println("⚠ Inesperado: Permitiu criar com TxID duplicado")
	}
	fmt.Println()

	// ==================================================
	// Comparação
	// ==================================================
	fmt.Println("════════════════════════════════════════════════")
	fmt.Println("COMPARAÇÃO POST vs PUT")
	fmt.Println("════════════════════════════════════════════════")
	fmt.Println()

	fmt.Println("POST (sem TxID):")
	fmt.Printf("  TxID: %s\n", charge1.TxID)
	fmt.Printf("  Controle: API gerencia\n")
	fmt.Printf("  Idempotência: Não garantida\n")
	fmt.Println()

	fmt.Println("PUT (com TxID):")
	fmt.Printf("  TxID: %s\n", charge2.TxID)
	fmt.Printf("  Controle: Aplicação gerencia\n")
	fmt.Printf("  Idempotência: Garantida (mesmo TxID = mesmo recurso)\n")
	fmt.Println()

	fmt.Println("Quando usar PUT:")
	fmt.Println("  ✓ Quando precisa de idempotência garantida")
	fmt.Println("  ✓ Para rastreamento com IDs próprios")
	fmt.Println("  ✓ Integração com sistemas legados")
	fmt.Println("  ✓ Retries seguros após timeout")
	fmt.Println()

	fmt.Println("Quando usar POST:")
	fmt.Println("  ✓ Caso de uso mais simples")
	fmt.Println("  ✓ Não precisa controlar TxID")
	fmt.Println("  ✓ API garante unicidade")
	fmt.Println()

	fmt.Println("✓ Cenário executado com sucesso!")

	return nil
}

// generateCustomTxID gera um TxID customizado válido (32 caracteres alfanuméricos)
func generateCustomTxID() string {
	// Usa timestamp + prefixo para garantir unicidade
	timestamp := time.Now().UnixNano()
	prefix := "CUSTOM"

	// Formata como string alfanumérica de 32 caracteres
	txid := fmt.Sprintf("%s%026d", prefix, timestamp)

	// Garante 32 caracteres exatos
	if len(txid) > 32 {
		txid = txid[:32]
	}

	return txid
}

func printFooter() {
	fmt.Println()
	fmt.Println("=====================================")
	fmt.Println("Cenário concluído!")
	fmt.Println("=====================================")
}
