package middleware

import (
	"fmt"
	"strings"

	client "github.com/Aran404/Token-Checker/Internal/Client"
)

func NewTokenInstance(token, proxy string) (*Instance, error) {
	options := client.NewOptions().
		SetNewCookieJar().
		SetProxy(proxy).
		SetTimeout(60)

	newClient, err := options.NewClient()

	if strings.Contains(token, ":") {
		token = strings.Split(token, ":")[2]
	}

	if err != nil {
		return nil, fmt.Errorf("could not setup TLS-Client, error: %v", err)
	}

	c := &Instance{
		Token:         token,
		Client:        *newClient,
		SuperProperty: SuperProperty,
	}

	if err := c.SetSession(); err != nil {
		return nil, err
	}

	isLocked, err := c.CheckToken()

	if err != nil {
		return nil, err
	}

	if isLocked {
		return nil, fmt.Errorf("Non Usable -> %v", func() string {
			if strings.Contains(token, ":") {
				return strings.Split(token, ":")[2]
			}

			return token
		}())
	}

	return c, nil
}
