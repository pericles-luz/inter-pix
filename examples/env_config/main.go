package main

import (
	"context"
	"fmt"
	"log"

	interpix "github.com/pericles-luz/inter-pix"
	"github.com/pericles-luz/inter-pix/pix/cobranca"
)

func main() {
	// Opção 1: Carregar do arquivo .env padrão no diretório atual
	// A função irá procurar por um arquivo .env
	client, err := interpix.NewClientFromEnv()
	if err != nil {
		log.Fatalf("Erro ao criar cliente: %v", err)
	}
	defer client.Close()

	// Opção 2: Especificar o caminho do arquivo .env
	// client, err := interpix.NewClientFromEnv(".env.production")
	// if err != nil {
	//     log.Fatalf("Erro ao criar cliente: %v", err)
	// }
	// defer client.Close()

	// Opção 3: Carregar manualmente e usar LoadConfigFromEnv
	// if err := interpix.LoadEnv(); err != nil {
	//     log.Printf("Aviso: não foi possível carregar .env: %v", err)
	// }
	// cfg, err := interpix.LoadConfigFromEnv()
	// if err != nil {
	//     log.Fatalf("Erro ao carregar configuração: %v", err)
	// }
	// Aqui você pode modificar cfg antes de criar o cliente
	// client, err := interpix.NewClient(
	//     interpix.WithCredentials(cfg.ClientID, cfg.ClientSecret),
	//     interpix.WithCertificate(cfg.CertPath, cfg.KeyPath),
	//     interpix.WithEnvironment(cfg.Environment),
	// )

	// Exemplo: Criar uma cobrança Pix
	ctx := context.Background()

	req := &cobranca.CreateChargeRequest{
		Calendario: cobranca.Calendario{
			Expiracao: 3600, // 1 hora
		},
		Devedor: &cobranca.Devedor{
			CPF:  "12345678900",
			Nome: "João da Silva",
		},
		Valor: cobranca.Valor{
			Original: "100.50",
		},
		Chave: "sua-chave-pix-aqui", // Sua chave Pix (CPF, email, telefone, etc)
		SolicitacaoPagador: "Pagamento de serviço",
	}

	charge, err := client.Cobranca.CreateCharge(ctx, req)
	if err != nil {
		log.Fatalf("Erro ao criar cobrança: %v", err)
	}

	fmt.Printf("Cobrança criada com sucesso!\n")
	fmt.Printf("TxID: %s\n", charge.TxID)
	fmt.Printf("Status: %s\n", charge.Status)
	if charge.Loc != nil {
		fmt.Printf("Location: %s\n", charge.Loc.Location)
	}
	if charge.PixCopiaECola != "" {
		fmt.Printf("\nPix Copia e Cola:\n%s\n", charge.PixCopiaECola)
	}
}
