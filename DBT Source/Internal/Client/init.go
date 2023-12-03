package client

import (
	tls_client "github.com/bogdanfinn/tls-client"
	"github.com/bogdanfinn/tls-client/profiles"
)

func NewOptions() ClientOptions {
	options := []tls_client.HttpClientOption{
		tls_client.WithClientProfile(profiles.Chrome_117),
		tls_client.WithRandomTLSExtensionOrder(),
		tls_client.WithInsecureSkipVerify(),
	}

	clientSettings := new(Options)
	clientSettings.Settings = options

	return clientSettings
}

func (i *Options) SetTimeout(n int) *Options {
	i.Settings = append(i.Settings, tls_client.WithTimeout(n))
	return i
}

func (i *Options) SetNewCookieJar() *Options {
	jar := tls_client.NewCookieJar()

	i.Settings = append(i.Settings, tls_client.WithCookieJar(jar))
	return i
}

func (i *Options) SetNotFollowRedirects() *Options {
	i.Settings = append(i.Settings, tls_client.WithNotFollowRedirects())
	return i
}

func (i *Options) SetProxy(proxy string) *Options {
	if proxy != "" {
		i.Settings = append(i.Settings, tls_client.WithProxyUrl("http://"+proxy))
	}

	return i
}

func (i *Options) NewClient() (*tls_client.HttpClient, error) {
	client, err := tls_client.NewHttpClient(tls_client.NewNoopLogger(), i.Settings...)

	if err != nil {
		return nil, err
	}

	return &client, nil
}
