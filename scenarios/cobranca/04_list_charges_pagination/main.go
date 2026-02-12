package main

import (
	"context"
	"fmt"
	"log"
	"time"

	interpix "github.com/pericles-luz/inter-pix"
	"github.com/pericles-luz/inter-pix/pix/cobranca"
)

const (
	ScenarioName        = "04_list_charges_pagination"
	ScenarioDescription = "Listar cobranças com paginação e filtros"
	ScenarioCategory    = "Happy Path"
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
}

func runScenario(ctx context.Context, client *interpix.Client) error {
	fmt.Println("Passo 1: Listar cobranças dos últimos 30 dias...")

	// Define período de busca (últimos 30 dias)
	dataFim := time.Now()
	dataInicio := dataFim.AddDate(0, 0, -30)

	// Primeira página
	params := &cobranca.ListChargesParams{
		Inicio:     dataInicio.Format("2006-01-02T15:04:05Z"),
		Fim:        dataFim.Format("2006-01-02T15:04:05Z"),
		PaginaAtual: 0,
		ItensPorPagina: 5,
	}

	result, err := client.Cobranca.ListCharges(ctx, params)
	if err != nil {
		return fmt.Errorf("erro ao listar cobranças: %w", err)
	}

	fmt.Printf("✓ Listagem realizada com sucesso\n")
	fmt.Printf("  Total de cobranças: %d\n", result.Parametros.QuantidadeTotal)
	fmt.Printf("  Cobranças retornadas: %d\n", result.Parametros.QuantidadeRegistros)
	fmt.Printf("  Página atual: %d\n", result.Parametros.PaginaAtual)
	fmt.Println()

	if len(result.Cob) == 0 {
		fmt.Println("⚠ Nenhuma cobrança encontrada no período.")
		fmt.Println("  Dica: Execute cenário 01_create_simple primeiro para criar cobranças")
		return nil
	}

	fmt.Println("Cobranças na página 1:")
	fmt.Println("─────────────────────────────────────")
	for i, charge := range result.Cob {
		fmt.Printf("%d. TxID: %s\n", i+1, charge.TxID)
		fmt.Printf("   Status: %s\n", charge.Status)
		fmt.Printf("   Valor: R$ %s\n", charge.Valor.Original)
		fmt.Printf("   Criação: %s\n", charge.Calendario.Criacao)
		if charge.Devedor != nil {
			fmt.Printf("   Devedor: %s\n", charge.Devedor.Nome)
		}
		fmt.Println()
	}

	// Passo 2: Testar paginação (próxima página)
	if result.Parametros.QuantidadeTotal > result.Parametros.QuantidadeRegistros {
		fmt.Println("Passo 2: Buscar próxima página...")

		params.PaginaAtual = 1 // Segunda página

		result2, err := client.Cobranca.ListCharges(ctx, params)
		if err != nil {
			return fmt.Errorf("erro ao buscar página 2: %w", err)
		}

		fmt.Printf("✓ Página 2 carregada\n")
		fmt.Printf("  Cobranças retornadas: %d\n", result2.Parametros.QuantidadeRegistros)
		fmt.Println()

		if len(result2.Cob) > 0 {
			fmt.Println("Cobranças na página 2:")
			fmt.Println("─────────────────────────────────────")
			for i, charge := range result2.Cob {
				fmt.Printf("%d. TxID: %s\n", i+1, charge.TxID)
				fmt.Printf("   Status: %s\n", charge.Status)
				fmt.Println()
			}
		}
	} else {
		fmt.Println("Passo 2: Paginação não necessária")
		fmt.Println("  Todas as cobranças cabem na primeira página")
		fmt.Println()
	}

	// Passo 3: Filtrar por status
	fmt.Println("Passo 3: Filtrar apenas cobranças ATIVAS...")

	paramsFiltered := &cobranca.ListChargesParams{
		Inicio:         dataInicio.Format("2006-01-02T15:04:05Z"),
		Fim:            dataFim.Format("2006-01-02T15:04:05Z"),
		PaginaAtual:    0,
		ItensPorPagina: 10,
		Status:         "ATIVA",
	}

	resultFiltered, err := client.Cobranca.ListCharges(ctx, paramsFiltered)
	if err != nil {
		return fmt.Errorf("erro ao filtrar cobranças: %w", err)
	}

	fmt.Printf("✓ Filtro aplicado com sucesso\n")
	fmt.Printf("  Cobranças ATIVAS encontradas: %d\n", resultFiltered.Parametros.QuantidadeRegistros)
	fmt.Println()

	if len(resultFiltered.Cob) > 0 {
		fmt.Println("Cobranças ATIVAS:")
		fmt.Println("─────────────────────────────────────")
		for i, charge := range resultFiltered.Cob {
			fmt.Printf("%d. TxID: %s | Valor: R$ %s\n", i+1, charge.TxID, charge.Valor.Original)
		}
		fmt.Println()
	}

	fmt.Println("✓ Cenário executado com sucesso!")
	fmt.Println()
	fmt.Println("Observações:")
	fmt.Println("  • ListCharges suporta paginação eficiente")
	fmt.Println("  • Filtros por status ajudam a focar em cobranças específicas")
	fmt.Println("  • Período de busca é obrigatório (início e fim)")
	fmt.Println("  • Use PaginaAtual e ItensPorPagina para navegar resultados")

	return nil
}

func printFooter() {
	fmt.Println()
	fmt.Println("=====================================")
	fmt.Println("Cenário concluído!")
	fmt.Println("=====================================")
}
