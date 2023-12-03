package middleware

import (
	"fmt"
	"sync"

	client "github.com/Aran404/Token-Checker/Internal/Client"
	types "github.com/Aran404/Token-Checker/Internal/Types"
)

var (
	Mutex *sync.Mutex
	Stats *types.StatsList
)

func NewInstance(s *types.StatsList) *Instance {
	Mutex = &sync.Mutex{}
	Stats = s

	return &Instance{}
}

func (in Instance) NewTokenInstance(token, proxy string) (*Client, error) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(r)
		}
	}()

	options := client.NewOptions()
	options.SetNewCookieJar()

	if proxy != "" {
		options.SetProxy("http://" + proxy)
	}

	options.SetTimeout(60)

	newClient, err := options.NewClient()

	if err != nil {
		return nil, fmt.Errorf("could not setup TLS-Client, error: %v", err)
	}

	c := &Client{
		Token:    token,
		Client:   *newClient,
		BoostObj: make(map[string]*CheckBoosts),
		InfoObj:  make(map[string]*TokenInformation),
		NitroObj: make(map[string]*CheckNitro),
		Mutex:    new(sync.Mutex),
	}

	if err := c.SetSession(); err != nil {
		return nil, err
	}

	return c, nil
}
