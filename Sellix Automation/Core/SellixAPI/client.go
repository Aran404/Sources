package sellix

import (
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	Endpoint string = "https://dev.sellix.io/v1"
)

func NewSellixClient(Bearer, SellixMerchant, WebhookSecret string) *Instance {
	return &Instance{
		Client:         &http.Client{Timeout: 180 * time.Second},
		Bearer:         Bearer,
		SellixMerchant: SellixMerchant,
		WebhookSecret:  WebhookSecret,
	}
}

func (in *Instance) Request(method, url string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequest(strings.ToUpper(method), url, body)

	if err != nil {
		return nil, err
	}

	req.Header.Add("Authorization", "Bearer "+in.Bearer)

	if in.SellixMerchant != "" {
		req.Header.Add("X-Sellix-Merchant", in.SellixMerchant)
	}

	resp, err := in.Client.Do(req)

	if err != nil {
		return nil, err
	}

	return resp, nil
}
