package checker

import (
	"fmt"

	client "github.com/Aran404/Token-Checker/Internal/Client"
	tls_client "github.com/bogdanfinn/tls-client"
)

type Client struct {
	Client tls_client.HttpClient
}

type Response struct {
	Error        error
	IsInvalid    bool
	IsValid      bool
	IsThreeMonth bool
	Expiry       int // Days
}

type GiftResponse struct {
	Error     error
	IsInvalid bool
	IsUsed    bool
	IsPromo   bool
	IsBasic   bool
	Expiry    int // Days
}

func NewInstance(proxy string) (*Client, error) {
	options := client.NewOptions()
	options.SetNewCookieJar()
	options.SetTimeout(60)

	if proxy != "" {
		options.SetProxy("http://" + proxy)
	}

	newClient, err := options.NewClient()

	if err != nil {
		return nil, fmt.Errorf("could not setup TLS-Client, error: %v", err)
	}

	c := &Client{
		Client: *newClient,
	}

	if err := c.SetSession(); err != nil {
		return nil, err
	}

	return c, nil
}
