package http

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
)

// LoadTLSConfig loads a TLS configuration from certificate and key files
func LoadTLSConfig(certPath, keyPath string) (*tls.Config, error) {
	// Load the client certificate and private key
	cert, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load certificate and key: %w", err)
	}

	// Load system CA certificates
	caCertPool, err := x509.SystemCertPool()
	if err != nil {
		// If system pool is not available, create a new pool
		caCertPool = x509.NewCertPool()
	}

	// Create TLS configuration
	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{cert},
		RootCAs:      caCertPool,
		MinVersion:   tls.VersionTLS12,
	}

	return tlsConfig, nil
}

// ValidateCertificate validates that the certificate and key files exist and are readable
func ValidateCertificate(certPath, keyPath string) error {
	// Check if certificate file exists
	if _, err := os.Stat(certPath); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("certificate file not found: %s", certPath)
		}
		return fmt.Errorf("cannot access certificate file: %w", err)
	}

	// Check if key file exists
	if _, err := os.Stat(keyPath); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("private key file not found: %s", keyPath)
		}
		return fmt.Errorf("cannot access private key file: %w", err)
	}

	// Try to load the certificate pair to validate it
	_, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil {
		return fmt.Errorf("invalid certificate or key: %w", err)
	}

	return nil
}
