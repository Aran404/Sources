package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
)

func (in *Instance) Scrape(l *[]string, endpoint string) error {
	var Response StandardResponse

	response := in.AuthedRequest("GET", endpoint, nil)

	if response.Error != nil {
		return response.Error
	}

	if !response.Ok {
		return fmt.Errorf(ErrorOnScrape, response.StatusCode, string(response.Body))
	}

	if err := json.NewDecoder(bytes.NewBuffer(response.Body)).Decode(&Response); err != nil {
		return err
	}

	for _, f := range Response {
		*l = append(*l, f.ID)
	}

	return nil
}

func (in *Instance) ScrapeConnections() error {
	var Response ConnectionResponse

	response := in.AuthedRequest("GET", "https://discord.com/api/v9/users/@me/connections", nil)

	if response.Error != nil {
		return response.Error
	}

	if !response.Ok {
		return fmt.Errorf(ErrorOnScrape, response.StatusCode, string(response.Body))
	}

	if err := json.NewDecoder(bytes.NewBuffer(response.Body)).Decode(&Response); err != nil {
		return err
	}

	for _, f := range Response {
		in.Connections = append(in.Connections, "https://discord.com/api/v9/users/@me/connections/"+f.Type+"/"+f.ID)
	}

	return nil
}

func (in *Instance) GetFriends() error {
	url := `https://discord.com/api/v9/users/@me/relationships`

	return in.Scrape(&in.Friends, url)
}

func (in *Instance) GetGuilds() error {
	url := `https://discord.com/api/v9/users/@me/guilds`

	return in.Scrape(&in.Guilds, url)
}

func (in *Instance) GetDms() error {
	url := `https://discord.com/api/v9/users/@me/channels`

	return in.Scrape(&in.DMs, url)
}

func (in *Instance) GetAuthorizedApps() error {
	url := `https://discord.com/api/v9/oauth2/tokens`

	return in.Scrape(&in.AuthorizedApps, url)
}

func (in *Instance) GetBilling() error {
	url := `https://discord.com/api/v9/users/@me/billing/payment-sources`

	return in.Scrape(&in.PaymentIDs, url)
}

func (in *Instance) ScraperTasks() (errs []error) {
	Tasks := []func() error{
		in.GetBilling,
		in.GetDms,
		in.GetFriends,
		in.GetAuthorizedApps,
		in.GetGuilds,
		in.ScrapeConnections,
	}

	for _, task := range Tasks {
		if err := task(); err != nil {
			errs = append(errs, err)
		}
	}

	return
}
