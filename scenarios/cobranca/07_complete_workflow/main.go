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
	ScenarioName        = "07_complete_workflow"
	ScenarioDescription = "Fluxo completo do ciclo de vida de uma cobrança"
	ScenarioCategory    = "Workflow Completo"
)

func main() {
	printHeader()

	// Carrega cliente do .env
	client, err := interpix.NewClientFromEnv()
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
	fmt.Println("Este cenário demonstra o ciclo de vida completo:")
	fmt.Println("  CREATE → GET → UPDATE → LIST → CANCEL")
	fmt.Println()
}

func runScenario(ctx context.Context, client *interpix.Client) error {
	// ==================================================
	// Step 1: CREATE - Criar cobrança inicial
	// ==================================================
	fmt.Println("Step 1: CREATE - Criar cobrança inicial...")

	pixKey := os.Getenv("INTER_PIX_KEY")
	if pixKey == "" {
		return fmt.Errorf("INTER_PIX_KEY não configurada no .env")
	}

	createReq := &cobranca.CreateChargeRequest{
		Calendario: cobranca.Calendario{
			Expiracao: 3600,
		},
		Devedor: &cobranca.Devedor{
			CPF:  "12345678909",
			Nome: "Cliente Workflow Completo",
		},
		Valor: cobranca.Valor{
			Original: "75.00",
		},
		Chave:              pixKey,
		SolicitacaoPagador: "Pedido #12345 - Teste workflow completo",
	}

	charge, err := client.Cobranca.CreateCharge(ctx, createReq)
	if err != nil {
		return fmt.Errorf("erro no CREATE: %w", err)
	}

	fmt.Printf("✓ CREATE bem-sucedido\n")
	fmt.Printf("  TxID: %s\n", charge.TxID)
	fmt.Printf("  Status: %s\n", charge.Status)
	fmt.Printf("  Revisão: %d\n", charge.Revisao)
	fmt.Println()

	txID := charge.TxID

	// ==================================================
	// Step 2: GET - Consultar cobrança criada
	// ==================================================
	fmt.Println("Step 2: GET - Consultar a cobrança...")

	getCharge, err := client.Cobranca.GetCharge(ctx, txID)
	if err != nil {
		return fmt.Errorf("erro no GET: %w", err)
	}

	fmt.Printf("✓ GET bem-sucedido\n")
	fmt.Printf("  TxID: %s\n", getCharge.TxID)
	fmt.Printf("  Status: %s\n", getCharge.Status)
	fmt.Printf("  Valor: R$ %s\n", getCharge.Valor.Original)
	fmt.Printf("  Devedor: %s\n", getCharge.Devedor.Nome)
	fmt.Println()

	// ==================================================
	// Step 3: UPDATE - Atualizar informações
	// ==================================================
	fmt.Println("Step 3: UPDATE - Atualizar dados do devedor...")

	updateReq := &cobranca.UpdateChargeRequest{
		Devedor: &cobranca.Devedor{
			CPF:  "98765432100",
			Nome: "Cliente Workflow Atualizado",
		},
		SolicitacaoPagador: "Pedido #12345 - Dados atualizados pelo cliente",
	}

	updateCharge, err := client.Cobranca.UpdateCharge(ctx, txID, updateReq)
	if err != nil {
		return fmt.Errorf("erro no UPDATE: %w", err)
	}

	fmt.Printf("✓ UPDATE bem-sucedido\n")
	fmt.Printf("  Revisão atualizada: %d → %d\n", getCharge.Revisao, updateCharge.Revisao)
	fmt.Printf("  Nome atualizado: %s → %s\n", getCharge.Devedor.Nome, updateCharge.Devedor.Nome)
	fmt.Println()

	// ==================================================
	// Step 4: LIST - Listar para encontrar nossa cobrança
	// ==================================================
	fmt.Println("Step 4: LIST - Buscar a cobrança na listagem...")

	dataFim := time.Now()
	dataInicio := dataFim.Add(-1 * time.Hour) // Última hora

	listParams := &cobranca.ListChargesParams{
		Inicio:         dataInicio.Format("2006-01-02T15:04:05Z"),
		Fim:            dataFim.Format("2006-01-02T15:04:05Z"),
		PaginaAtual:    0,
		ItensPorPagina: 10,
		Status:         "ATIVA",
	}

	listResult, err := client.Cobranca.ListCharges(ctx, listParams)
	if err != nil {
		return fmt.Errorf("erro no LIST: %w", err)
	}

	fmt.Printf("✓ LIST bem-sucedido\n")
	fmt.Printf("  Total de cobranças ativas: %d\n", listResult.Parametros.QuantidadeTotal)

	// Procura nossa cobrança na lista
	found := false
	for _, c := range listResult.Cob {
		if c.TxID == txID {
			found = true
			fmt.Printf("  ✓ Nossa cobrança encontrada na posição da lista\n")
			break
		}
	}

	if !found {
		fmt.Printf("  ⚠ Nossa cobrança não apareceu na lista (pode estar em outra página)\n")
	}
	fmt.Println()

	// ==================================================
	// Step 5: CANCEL - Cancelar a cobrança
	// ==================================================
	fmt.Println("Step 5: CANCEL - Cancelar a cobrança...")

	err = client.Cobranca.CancelCharge(ctx, txID)
	if err != nil {
		return fmt.Errorf("erro no CANCEL: %w", err)
	}

	fmt.Printf("✓ CANCEL bem-sucedido\n")
	fmt.Println()

	// ==================================================
	// Step 6: Verificação final
	// ==================================================
	fmt.Println("Step 6: Verificação final do status...")

	finalCharge, err := client.Cobranca.GetCharge(ctx, txID)
	if err != nil {
		return fmt.Errorf("erro na verificação final: %w", err)
	}

	fmt.Printf("✓ Verificação concluída\n")
	fmt.Printf("  Status final: %s\n", finalCharge.Status)
	fmt.Println()

	// ==================================================
	// Resumo do workflow
	// ==================================================
	fmt.Println("════════════════════════════════════")
	fmt.Println("RESUMO DO CICLO DE VIDA")
	fmt.Println("════════════════════════════════════")
	fmt.Println()
	fmt.Printf("TxID: %s\n", txID)
	fmt.Println()
	fmt.Println("Evolução do Status:")
	fmt.Printf("  1. CREATE:  %s\n", charge.Status)
	fmt.Printf("  2. GET:     %s\n", getCharge.Status)
	fmt.Printf("  3. UPDATE:  %s\n", updateCharge.Status)
	fmt.Printf("  4. CANCEL:  (operação executada)\n")
	fmt.Printf("  5. FINAL:   %s\n", finalCharge.Status)
	fmt.Println()
	fmt.Println("Evolução da Revisão:")
	fmt.Printf("  CREATE:  %d\n", charge.Revisao)
	fmt.Printf("  UPDATE:  %d\n", updateCharge.Revisao)
	fmt.Printf("  FINAL:   %d\n", finalCharge.Revisao)
	fmt.Println()
	fmt.Println("Operações Executadas:")
	fmt.Println("  ✓ CreateCharge  - Criou cobrança")
	fmt.Println("  ✓ GetCharge     - Consultou detalhes")
	fmt.Println("  ✓ UpdateCharge  - Atualizou dados")
	fmt.Println("  ✓ ListCharges   - Listou cobranças")
	fmt.Println("  ✓ CancelCharge  - Cancelou cobrança")
	fmt.Println()
	fmt.Println("✓ Workflow completo executado com sucesso!")

	return nil
}

func printFooter() {
	fmt.Println()
	fmt.Println("=====================================")
	fmt.Println("Cenário concluído!")
	fmt.Println("=====================================")
}
