package middleware

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	client "github.com/Aran404/Token-Checker/Internal/Client"
)

func (in *Instance) AgreeToTerms() error {
	url := `https://discord.com/api/v9/users/@me/agreements`
	payload := strings.NewReader(`{"terms":true,"privacy":true}`)

	resp := client.Request("PATCH", url, payload, in.TermHeaders(), false, in.Client)

	if resp.Error != nil {
		return resp.Error
	}

	return nil
}

func (in *Instance) GetServerInfo(invite string) error {
	in.Invite = invite
	url := `https://discord.com/api/v9/invites/` + invite + `?inputValue=` + invite + `&with_counts=true&with_expiration=true`

	resp := client.Request("GET", url, nil, in.GetServerHeaders(), false, in.Client)

	if resp.Error != nil {
		return resp.Error
	}

	if !resp.Ok {
		return fmt.Errorf("could not get server info, status code: %v", resp.StatusCode)
	}

	var Response Server

	if err := json.NewDecoder(bytes.NewBuffer(resp.Body)).Decode(&Response); err != nil {
		return err
	}

	in.ServerID = Response.GuildID
	in.ServerType = fmt.Sprint(Response.Type)
	in.ChannelID = Response.Channel.ID

	return nil
}

func (in *Instance) BuildContextHeader() string {
	ctx := fmt.Sprintf(`{"location":"Join Guild","location_guild_id":"%v","location_channel_id":"%v","location_channel_type":%v}`, in.ServerID, in.ChannelID, in.ServerType)

	return base64.StdEncoding.EncodeToString([]byte(ctx))
}

func (in *Instance) JoinServer() error {
	url := `https://discord.com/api/v9/invites/` + in.Invite
	payload := strings.NewReader(`{"session_id":"` + in.SessionID + `"}`)

	resp := client.Request("POST", url, payload, in.JoinHeaders(in.BuildContextHeader()), false, in.Client)

	if resp.Error != nil {
		return resp.Error
	}

	if !resp.Ok {
		if strings.Contains(string(resp.Body), "captcha_key") {
			return in.HandleCaptcha(resp.Body)
		}

		return fmt.Errorf("could not join, status code: %v, body: %v", resp.StatusCode, string(resp.Body))
	}

	return nil
}

func (in *Instance) Join(invite string) error {
	if strings.Contains(invite, ".gg/") {
		invite = strings.Split(invite, ".gg/")[1]
	} else if strings.Contains(invite, "invite/") {
		invite = strings.Split(invite, "invite/")[1]
	}

	if err := in.AgreeToTerms(); err != nil {
		return err
	}

	if err := in.GetServerInfo(invite); err != nil {
		return err
	}

	if err := in.JoinServer(); err != nil {
		return err
	}

	return nil
}
