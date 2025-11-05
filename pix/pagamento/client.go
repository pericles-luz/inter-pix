package pagamento

import (
	"github.com/pericles-luz/inter-pix/internal/auth"
	httpinternal "github.com/pericles-luz/inter-pix/internal/http"
)

// Client handles Pix Pagamento (payment) operations
type Client struct {
	httpClient *httpinternal.Client
	auth       *auth.Authenticator
	baseURL    string
}

// NewClient creates a new Pix Pagamento client
func NewClient(httpClient *httpinternal.Client, auth *auth.Authenticator, baseURL string) *Client {
	return &Client{
		httpClient: httpClient,
		auth:       auth,
		baseURL:    baseURL,
	}
}
