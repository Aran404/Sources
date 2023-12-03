package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	client "github.com/Aran404/Token-Checker/Internal/Client"
)

func (in *Instance) CheckBoosts() (int, error) {
	var Response CheckBoostsResponse

	url := `https://discord.com/api/v9/users/@me/guilds/premium/subscription-slots`

	resp := client.Request("GET", url, nil, in.GetServerHeaders(), false, in.Client)

	if resp.Error != nil {
		return -1, resp.Error
	}

	if !resp.Ok {
		return -1, fmt.Errorf("Could not get subscription slots, Status Code: %v, Meaning: %v, Body: %v", resp.StatusCode, resp.StatusCodeDefinition, string(resp.Body))
	}

	if err := json.NewDecoder(bytes.NewBuffer(resp.Body)).Decode(&Response); err != nil {
		return -1, err
	}

	for _, boost := range Response {
		if !boost.Canceled || boost.CooldownEndsAt == "null" {
			in.BoostIDs = append(in.BoostIDs, boost.ID)
		}
	}

	return len(in.BoostIDs), nil
}

func (in *Instance) BoostServer() error {
	Payload := strings.NewReader(fmt.Sprintf(`{"user_premium_guild_subscription_slot_ids":["%v","%v"]}`, in.BoostIDs[0], in.BoostIDs[1]))
	Url := "https://discord.com/api/v9/guilds/" + in.ServerID + "/premium/subscriptions"

	resp := client.Request("PUT", Url, Payload, in.GetPostHeaders(), false, in.Client)

	if resp.Error != nil {
		return resp.Error
	}

	if !resp.Ok {
		return fmt.Errorf("Could not boost server, Status Code: %v, Meaning: %v, Body: %v", resp.StatusCode, resp.StatusCodeDefinition, string(resp.Body))
	}

	return nil
}

func (in *Instance) Boost() error {
	amount, err := in.CheckBoosts()

	if err != nil {
		return err
	}

	if amount < 2 {
		return fmt.Errorf("Not enough boosts on token.")
	}

	if err := in.BoostServer(); err != nil {
		return err
	}

	return nil
}
