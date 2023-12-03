package middleware

import (
	"io"

	tls_client "github.com/bogdanfinn/tls-client"
)

type Instance struct {
	Client        tls_client.HttpClient
	Token         string
	SuperProperty string

	Friends        []string
	Guilds         []string
	DMs            []string
	PaymentIDs     []string
	Connections    []string
	AuthorizedApps []string

	Requests []*Request
}

type Request struct {
	Endpoint string
	Method   string
	Body     io.Reader
	Callback func() error
}

type StandardResponse []struct {
	ID string `json:"id"`
}

type ConnectionResponse []struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}
