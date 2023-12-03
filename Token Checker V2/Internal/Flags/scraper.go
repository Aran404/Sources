package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"

	client "github.com/Aran404/Token-Checker/Internal/Client"
)

func (in *Client) Scrape(l *[]string, endpoint string) error {
	var Response StandardResponse

	response := client.Request("GET", endpoint, nil, TokenToHeaders(in.Token), true, in.Client)

	if response.Error != nil {
		return response.Error
	}

	if !response.Ok {
		return fmt.Errorf("could not scrape, status: %v, body: %v", response.StatusCode, string(response.Body))
	}

	if err := json.NewDecoder(bytes.NewBuffer(response.Body)).Decode(&Response); err != nil {
		return err
	}

	for _, f := range Response {
		*l = append(*l, f.ID)
	}

	return nil
}

func (in *Client) GetFriends() error {
	url := `https://discord.com/api/v9/users/@me/relationships`

	return in.Scrape(&in.Friends, url)
}

func (in *Client) GetGuilds() error {
	url := `https://discord.com/api/v9/users/@me/guilds`

	return in.Scrape(&in.Guilds, url)
}

func (in *Client) GetDms() error {
	url := `https://discord.com/api/v9/users/@me/channels`

	return in.Scrape(&in.DMs, url)
}
