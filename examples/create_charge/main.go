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

func main() {
	// Load configuration from environment variables
	clientID := os.Getenv("INTER_CLIENT_ID")
	clientSecret := os.Getenv("INTER_CLIENT_SECRET")
	certPath := os.Getenv("INTER_CERT_PATH")
	keyPath := os.Getenv("INTER_KEY_PATH")
	pixKey := os.Getenv("INTER_PIX_KEY") // Your Pix key

	if clientID == "" || clientSecret == "" || certPath == "" || keyPath == "" {
		log.Fatal("Missing required environment variables: INTER_CLIENT_ID, INTER_CLIENT_SECRET, INTER_CERT_PATH, INTER_KEY_PATH")
	}

	if pixKey == "" {
		log.Fatal("Missing INTER_PIX_KEY environment variable")
	}

	// Create Inter Pix client
	client, err := interpix.NewClient(
		interpix.WithCredentials(clientID, clientSecret),
		interpix.WithCertificate(certPath, keyPath),
		interpix.WithEnvironment(interpix.Sandbox), // Use Sandbox for testing
	)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	// Create a context
	ctx := context.Background()

	// Create a Pix charge
	charge, err := client.Cobranca.CreateCharge(ctx, &cobranca.CreateChargeRequest{
		Calendario: cobranca.Calendario{
			Expiracao: 3600, // 1 hour
		},
		Devedor: &cobranca.Devedor{
			CPF:  "12345678909",
			Nome: "João Silva",
		},
		Valor: cobranca.Valor{
			Original: "10.50",
		},
		Chave:              pixKey,
		SolicitacaoPagador: "Pagamento de teste",
	})

	if err != nil {
		log.Fatalf("Failed to create charge: %v", err)
	}

	// Print charge details
	fmt.Println("Charge created successfully!")
	fmt.Printf("TxID: %s\n", charge.TxID)
	fmt.Printf("Status: %s\n", charge.Status)
	fmt.Printf("Amount: R$ %s\n", charge.Valor.Original)
	if charge.PixCopiaECola != "" {
		fmt.Printf("\nPix Copy-Paste Code:\n%s\n", charge.PixCopiaECola)
	}
	if charge.Location != "" {
		fmt.Printf("QR Code Location: %s\n", charge.Location)
	}

	// Retrieve the charge to verify
	fmt.Println("\nRetrieving charge details...")
	retrieved, err := client.Cobranca.GetCharge(ctx, charge.TxID)
	if err != nil {
		log.Fatalf("Failed to get charge: %v", err)
	}

	fmt.Printf("Retrieved charge - TxID: %s, Status: %s\n", retrieved.TxID, retrieved.Status)

	// List charges from the last 30 days
	fmt.Println("\nListing recent charges...")
	now := time.Now()
	list, err := client.Cobranca.ListCharges(ctx, &cobranca.ListChargesRequest{
		Inicio:         now.AddDate(0, 0, -30),
		Fim:            now,
		ItensPorPagina: 10,
	})

	if err != nil {
		log.Fatalf("Failed to list charges: %v", err)
	}

	fmt.Printf("Found %d charges\n", list.Parametros.QuantidadeTotal)
	for i, c := range list.Cob {
		fmt.Printf("%d. TxID: %s, Status: %s, Amount: R$ %s\n",
			i+1, c.TxID, c.Status, c.Valor.Original)
	}
}
