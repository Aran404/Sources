package middleware

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	client "github.com/Aran404/Token-Checker/Internal/Client"
	types "github.com/Aran404/Token-Checker/Internal/Types"
	websocket "github.com/Aran404/Token-Checker/Internal/Websocket"
	utils "github.com/Aran404/Token-Checker/Utils"
)

func NewTokenInstance(token, proxy, service, apiKey string) (*Instance, error) {
	options := client.NewOptions().
		SetNewCookieJar().
		SetProxy(proxy).
		SetTimeout(90)

	newClient, err := options.NewClient()

	if err != nil {
		return nil, fmt.Errorf("could not setup TLS-Client, error: %v", err)
	}

	if strings.Contains(token, ":") {
		token = strings.Split(token, ":")[2]
	}

	c := &Instance{
		Token:  token,
		Client: *newClient,
	}

	c.CaptchaService = service
	c.Proxy = proxy
	c.ApiKey = apiKey

	if err := c.SetSession(); err != nil {
		return nil, err
	}

	isLocked, err := c.CheckToken()

	if err != nil {
		return nil, err
	}

	if isLocked {
		utils.DeleteLine("Data/tokens.txt", token)

		return nil, types.ErrorNonUsableToken
	}

	d, _ := strconv.Atoi(BuildNumber)

	c.SessionID = websocket.KeepOnline(token, d)

	if c.SessionID == "" {
		return nil, errors.New("Could not open websocket.")
	}

	return c, nil
}
