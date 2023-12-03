package middleware

import (
	client "Sellix/Core/Client"
	logger "Sellix/Core/Log"
	sellix "Sellix/Core/SellixAPI"
)

func NewInstance(bearer, merchant, secret string) *Instance {
	sellixClient := sellix.NewSellixClient(bearer, merchant, secret)

	return &Instance{
		Sellix: sellixClient,
	}
}

func (in Instance) NewTokenInstance(token, proxy string) *Client {
	options := client.NewOptions()
	options.SetNewCookieJar()
	options.SetProxy(proxy)
	options.SetTimeout(60)

	newClient, err := options.NewClient()

	if err != nil {
		logger.LogError(logger.GetStackTrace(), "Could not setup TLS-Client, Error: %v", err)
		return nil
	}

	c := &Client{
		Token:  token,
		Client: *newClient,
		Sellix: in.Sellix,
	}

	if err := c.SetSession(); err != nil {
		return nil
	}

	return c
}
