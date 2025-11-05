package cobranca

import "time"

// CreateChargeRequest represents a request to create a Pix charge
type CreateChargeRequest struct {
	// TxID is the transaction identifier (optional, will be generated if not provided)
	TxID string `json:"txid,omitempty"`
	// Calendario defines the charge expiration and due date
	Calendario Calendario `json:"calendario"`
	// Devedor is the debtor information (optional)
	Devedor *Devedor `json:"devedor,omitempty"`
	// Valor is the charge amount
	Valor Valor `json:"valor"`
	// Chave is the Pix key of the receiver
	Chave string `json:"chave"`
	// SolicitacaoPagador is a message for the payer (optional)
	SolicitacaoPagador string `json:"solicitacaoPagador,omitempty"`
	// InfoAdicionais are additional information fields (optional)
	InfoAdicionais []InfoAdicional `json:"infoAdicionais,omitempty"`
}

// Calendario defines the charge calendar information
type Calendario struct {
	// Expiracao is the expiration time in seconds
	Expiracao int `json:"expiracao"`
	// Criacao is the creation timestamp (returned by API)
	Criacao string `json:"criacao,omitempty"`
	// DataDeVencimento is the due date in YYYY-MM-DD format (optional, for scheduled charges)
	DataDeVencimento string `json:"dataDeVencimento,omitempty"`
}

// Devedor represents the debtor (payer) information
type Devedor struct {
	// CPF is the CPF of the debtor (use this OR CNPJ, not both)
	CPF string `json:"cpf,omitempty"`
	// CNPJ is the CNPJ of the debtor (use this OR CPF, not both)
	CNPJ string `json:"cnpj,omitempty"`
	// Nome is the name of the debtor
	Nome string `json:"nome"`
}

// Valor represents the charge amount
type Valor struct {
	// Original is the original amount in BRL (format: "123.45")
	Original string `json:"original"`
	// Modalidade is the change modality (optional)
	Modalidade int `json:"modalidade,omitempty"`
}

// InfoAdicional represents additional information
type InfoAdicional struct {
	// Nome is the field name
	Nome string `json:"nome"`
	// Valor is the field value
	Valor string `json:"valor"`
}

// ChargeResponse represents the response from charge operations
type ChargeResponse struct {
	// TxID is the transaction identifier
	TxID string `json:"txid"`
	// Revisao is the revision number
	Revisao int `json:"revisao"`
	// Calendario is the charge calendar
	Calendario Calendario `json:"calendario"`
	// Devedor is the debtor information
	Devedor *Devedor `json:"devedor,omitempty"`
	// Valor is the charge amount
	Valor Valor `json:"valor"`
	// Chave is the Pix key
	Chave string `json:"chave"`
	// Status is the charge status (ATIVA, CONCLUIDA, REMOVIDA_PELO_USUARIO_RECEBEDOR, etc.)
	Status string `json:"status"`
	// SolicitacaoPagador is the message for the payer
	SolicitacaoPagador string `json:"solicitacaoPagador,omitempty"`
	// InfoAdicionais are additional information fields
	InfoAdicionais []InfoAdicional `json:"infoAdicionais,omitempty"`
	// Loc is the location object with QR code information
	Loc *Location `json:"loc,omitempty"`
	// Location is the URL for the charge location
	Location string `json:"location,omitempty"`
	// PixCopiaECola is the Pix copy-paste code
	PixCopiaECola string `json:"pixCopiaECola,omitempty"`
}

// Location represents the QR code location information
type Location struct {
	// ID is the location identifier
	ID int `json:"id"`
	// Location is the location URL
	Location string `json:"location"`
	// TipoCob is the charge type
	TipoCob string `json:"tipoCob"`
	// Criacao is the creation timestamp
	Criacao string `json:"criacao,omitempty"`
}

// ListChargesRequest represents a request to list charges
type ListChargesRequest struct {
	// Inicio is the start date (required)
	Inicio time.Time
	// Fim is the end date (required)
	Fim time.Time
	// CPF is the debtor's CPF (optional filter)
	CPF string
	// CNPJ is the debtor's CNPJ (optional filter)
	CNPJ string
	// Status is the charge status filter (optional: ATIVA, CONCLUIDA, REMOVIDA_PELO_USUARIO_RECEBEDOR)
	Status string
	// PaginaAtual is the current page number (default: 0)
	PaginaAtual int
	// ItensPorPagina is the number of items per page (default: 100, max: 1000)
	ItensPorPagina int
}

// ListChargesResponse represents the response from list charges
type ListChargesResponse struct {
	// Parametros are the request parameters
	Parametros Parametros `json:"parametros"`
	// Cob is the list of charges
	Cob []ChargeResponse `json:"cob"`
}

// Parametros represents the pagination parameters
type Parametros struct {
	// Inicio is the start date
	Inicio string `json:"inicio"`
	// Fim is the end date
	Fim string `json:"fim"`
	// PaginaAtual is the current page
	PaginaAtual int `json:"paginaAtual"`
	// ItensPorPagina is the number of items per page
	ItensPorPagina int `json:"itensPorPagina"`
	// QuantidadeDePaginas is the total number of pages
	QuantidadeDePaginas int `json:"quantidadeDePaginas"`
	// QuantidadeTotal is the total number of items
	QuantidadeTotal int `json:"quantidadeTotal"`
}

// UpdateChargeRequest represents a request to update a charge
type UpdateChargeRequest struct {
	// Calendario defines the charge expiration and due date
	Calendario *Calendario `json:"calendario,omitempty"`
	// Devedor is the debtor information
	Devedor *Devedor `json:"devedor,omitempty"`
	// Valor is the charge amount
	Valor *Valor `json:"valor,omitempty"`
	// SolicitacaoPagador is a message for the payer
	SolicitacaoPagador *string `json:"solicitacaoPagador,omitempty"`
	// InfoAdicionais are additional information fields
	InfoAdicionais []InfoAdicional `json:"infoAdicionais,omitempty"`
}

// Charge statuses
const (
	StatusAtiva                      = "ATIVA"
	StatusConcluida                  = "CONCLUIDA"
	StatusRemovidaPeloUsuario        = "REMOVIDA_PELO_USUARIO_RECEBEDOR"
	StatusRemovidaPeloUsuarioRecedor = "REMOVIDA_PELO_USUARIO_RECEBEDOR"
)
