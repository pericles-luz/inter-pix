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
	ScenarioName        = "10_with_additional_info"
	ScenarioDescription = "Criar cobrança com recursos avançados"
	ScenarioCategory    = "Caso Avançado"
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
	fmt.Println("Recursos avançados demonstrados:")
	fmt.Println("  • Uso de CNPJ ao invés de CPF")
	fmt.Println("  • Array de InfoAdicionais")
	fmt.Println("  • Múltiplos campos adicionais")
	fmt.Println()
}

func runScenario(ctx context.Context, client *interpix.Client) error {
	fmt.Println("Passo 1: Criar cobrança com recursos avançados...")

	pixKey := os.Getenv("INTER_PIX_KEY")
	if pixKey == "" {
		return fmt.Errorf("INTER_PIX_KEY não configurada no .env")
	}

	// Cria cobrança com CNPJ e InfoAdicionais
	req := &cobranca.CreateChargeRequest{
		Calendario: cobranca.Calendario{
			Expiracao: 7200, // 2 horas
		},
		Devedor: &cobranca.Devedor{
			CNPJ: "12345678000195", // Usando CNPJ ao invés de CPF
			Nome: "Empresa Teste LTDA",
		},
		Valor: cobranca.Valor{
			Original: "150.00",
		},
		Chave:              pixKey,
		SolicitacaoPagador: "Pedido #98765 - Nota Fiscal 123456",
		InfoAdicionais: []cobranca.InfoAdicional{
			{
				Nome:  "Pedido",
				Valor: "#98765",
			},
			{
				Nome:  "Nota Fiscal",
				Valor: "NF-e 123456",
			},
			{
				Nome:  "Produto",
				Valor: "Licença de Software - Plano Enterprise",
			},
			{
				Nome:  "Validade",
				Valor: "12 meses",
			},
		},
	}

	charge, err := client.Cobranca.CreateCharge(ctx, req)
	if err != nil {
		return fmt.Errorf("erro ao criar cobrança: %w", err)
	}

	fmt.Printf("✓ Cobrança criada com sucesso\n")
	fmt.Println()

	// Exibe detalhes
	fmt.Println("Detalhes da Cobrança:")
	fmt.Println("═════════════════════════════════════")
	fmt.Printf("  TxID: %s\n", charge.TxID)
	fmt.Printf("  Status: %s\n", charge.Status)
	fmt.Printf("  Valor: R$ %s\n", charge.Valor.Original)
	fmt.Printf("  Expiração: %d segundos (2 horas)\n", charge.Calendario.Expiracao)
	fmt.Println()

	fmt.Println("Devedor (Empresa):")
	fmt.Println("─────────────────────────────────────")
	if charge.Devedor != nil {
		if charge.Devedor.CNPJ != "" {
			fmt.Printf("  CNPJ: %s\n", charge.Devedor.CNPJ)
		}
		fmt.Printf("  Razão Social: %s\n", charge.Devedor.Nome)
	}
	fmt.Println()

	fmt.Println("Solicitação ao Pagador:")
	fmt.Println("─────────────────────────────────────")
	fmt.Printf("  %s\n", charge.SolicitacaoPagador)
	fmt.Println()

	// Verifica se InfoAdicionais foram retornados
	if len(charge.InfoAdicionais) > 0 {
		fmt.Println("Informações Adicionais:")
		fmt.Println("─────────────────────────────────────")
		for i, info := range charge.InfoAdicionais {
			fmt.Printf("  %d. %s: %s\n", i+1, info.Nome, info.Valor)
		}
		fmt.Println()

		fmt.Printf("✓ Total de %d informações adicionais anexadas\n", len(charge.InfoAdicionais))
	} else {
		fmt.Println("⚠ InfoAdicionais não foram retornados na resposta")
		fmt.Println("  (Alguns campos opcionais podem não aparecer no response)")
	}
	fmt.Println()

	// Passo 2: Consultar para verificar todos os campos
	fmt.Println("Passo 2: Consultar cobrança para verificar campos...")

	verifyCharge, err := client.Cobranca.GetCharge(ctx, charge.TxID)
	if err != nil {
		return fmt.Errorf("erro ao consultar cobrança: %w", err)
	}

	fmt.Printf("✓ Cobrança consultada\n")
	fmt.Println()

	// Compara campos
	fmt.Println("Verificação de Campos:")
	fmt.Println("─────────────────────────────────────")

	if verifyCharge.Devedor != nil && verifyCharge.Devedor.CNPJ != "" {
		fmt.Printf("  ✓ CNPJ preservado: %s\n", verifyCharge.Devedor.CNPJ)
	} else {
		fmt.Printf("  ⚠ CNPJ não retornado na consulta\n")
	}

	if len(verifyCharge.InfoAdicionais) > 0 {
		fmt.Printf("  ✓ InfoAdicionais preservados: %d itens\n", len(verifyCharge.InfoAdicionais))
	} else {
		fmt.Printf("  ⚠ InfoAdicionais não retornados na consulta\n")
	}

	if verifyCharge.SolicitacaoPagador != "" {
		fmt.Printf("  ✓ SolicitacaoPagador preservado\n")
	}

	if verifyCharge.Calendario.Expiracao == 7200 {
		fmt.Printf("  ✓ Expiração customizada preservada: 2 horas\n")
	}
	fmt.Println()

	fmt.Println("✓ Cenário executado com sucesso!")
	fmt.Println()
	fmt.Println("Observações:")
	fmt.Println("  • CNPJ é alternativa a CPF para empresas")
	fmt.Println("  • InfoAdicionais permite anexar metadados estruturados")
	fmt.Println("  • Útil para rastreabilidade (pedido, NF, produto)")
	fmt.Println("  • Máximo de campos adicionais conforme documentação")
	fmt.Println("  • SolicitacaoPagador aparece na tela de pagamento")
	fmt.Println("  • Expiração pode ser customizada (segundos)")

	return nil
}

func printFooter() {
	fmt.Println()
	fmt.Println("=====================================")
	fmt.Println("Cenário concluído!")
	fmt.Println("=====================================")
}
