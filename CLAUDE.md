# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**inter-pix** is a Go SDK for integrating with Banco Inter's Pix API. It provides a simplified interface for performing Pix operations such as creating charges, processing payments, managing webhooks, and consulting transactions.

- **Language**: Go 1.24.5
- **Module**: `github.com/pericles-luz/inter-pix`
- **API Documentation**: https://developers.inter.co/references/pix

## Development Commands

### Building
```bash
/usr/local/go/bin/go build ./...
```

### Running Tests
```bash
# Run all tests
/usr/local/go/bin/go test ./...

# Run tests with coverage
/usr/local/go/bin/go test -cover ./...

# Run tests with verbose output
/usr/local/go/bin/go test -v ./...

# Run a specific test
/usr/local/go/bin/go test -run TestName ./path/to/package

# Run integration tests (if tagged)
/usr/local/go/bin/go test -tags=integration ./...
```

### Code Quality
```bash
# Format code
/usr/local/go/bin/go fmt ./...

# Run go vet
/usr/local/go/bin/go vet ./...

# Run staticcheck (if installed)
staticcheck ./...
```

### Dependencies
```bash
# Download dependencies
/usr/local/go/bin/go mod download

# Update dependencies
/usr/local/go/bin/go get -u ./...

# Tidy dependencies
/usr/local/go/bin/go mod tidy
```

## Architecture

### API Client Structure

The SDK follows standard Go patterns for API clients:

- **Client**: Main client struct that holds configuration (credentials, certificates, base URL)
- **Authentication**: Uses OAuth 2.0 with client certificates for secure API access
- **Resources**: Organized by Pix operation types (cobranças, pagamentos, webhooks, etc.)

### Banco Inter Pix API Operations

The API provides three main categories:

1. **Pix Cobrança** (Pix Charges): Create immediate or scheduled Pix charges with QR codes
2. **Pix Pagamento** (Pix Payments): Make direct payment transfers
3. **Pix Automático** (Automatic Pix): Handle recurring payments automatically

### Authentication Flow

Banco Inter requires:
1. Certificate-based authentication (mTLS)
2. OAuth 2.0 token management
3. Sandbox and production environments with different endpoints

### Error Handling

API errors should be wrapped with context and follow Go error handling best practices. Include:
- HTTP status codes
- API error messages and codes
- Request/response logging for debugging

### Testing Strategy

- **Unit tests**: Mock HTTP responses for each API operation
- **Integration tests**: Use sandbox environment with test credentials
- **Examples**: Provide working examples in `examples/` directory

## Configuration

Expected configuration items:
- Client ID and Client Secret
- Certificate and private key paths (PEM format)
- Environment selection (sandbox/production)
- Timeout and retry policies

## Common Patterns

### Client Initialization
```go
client, err := interpix.NewClient(
    interpix.WithCredentials(clientID, clientSecret),
    interpix.WithCertificate(certPath, keyPath),
    interpix.WithEnvironment(interpix.Sandbox),
)
```

### Making API Calls
Follow the pattern of returning structured responses and errors:
```go
charge, err := client.Pix.CreateCharge(ctx, request)
if err != nil {
    // Handle error
}
```

### Context Usage
All API methods should accept `context.Context` as the first parameter for cancellation and timeout support.
