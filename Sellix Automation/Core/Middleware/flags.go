package middleware

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	client "Sellix/Core/Client"
)

func (in *Client) WithNitroCheck(token string) (bool, error) {
	var (
		Response *CheckBoosts
		Err      error
	)

	for n, v := range in.BoostObj {
		if n == token {
			Response = v
		}
	}

	if Response == nil {
		Response, Err = in.GetBoosts(token)

		if Err != nil {
			return false, Err
		}

	}

	in.Reason = "No Nitro"

	return len(*Response) >= 1, nil
}

func (in *Client) WithBoostsCheck(token string) (bool, error) {
	var FreeBoosts int32

	Response, err := in._GetBoosts(token)

	if err != nil {
		return false, err
	}

	for _, k := range *Response {
		if !k.Canceled && k.CooldownEndsAt == "null" {
			FreeBoosts++
		}
	}

	in.Reason = "Insufficient Boosts"

	return FreeBoosts == 2, nil
}

func (in *Client) WithLockCheck(token string) (bool, error) {
	request := client.Request("GET", "https://discord.com/api/v9/users/@me/relationships", nil, TokenToHeaders(token), true, in.Client)

	if request.Error != nil {
		return false, request.Error
	}

	in.Reason = "Locked"

	return request.StatusCode == 403, nil
}

func (in *Client) WithInvalidCheck(token string) (bool, error) {
	request := client.Request("GET", "https://discord.com/api/v9/users/@me/relationships", nil, TokenToHeaders(token), true, in.Client)

	if request.Error != nil {
		return false, request.Error
	}

	in.Reason = "Invalid"

	return request.StatusCode == 401, nil
}

func (in *Client) WithEVCheck(token string) (bool, error) {
	Response, err := in._GetTokenInformation(token)

	if err != nil {
		return false, err
	}

	in.Reason = "Not Email Verified"

	return Response.Email != "", nil
}

func (in *Client) WithPVCheck(token string) (bool, error) {
	Response, err := in._GetTokenInformation(token)

	if err != nil {
		return false, err
	}

	in.Reason = "Not Phone Verified"

	return Response.Phone != "", nil
}

// func (in *Client) WithFVCheck(token string) (bool, error) {
// 	Response, err := in._GetTokenInformation(token)

// 	if err != nil {
// 		return false, err
// 	}

// 	return Response.Phone != "" && Response.Email != "", nil
// }

func (in *Client) CheckNitroExpiry(token string, threshold uint) (bool, error) {
	request := client.Request("GET", "https://discord.com/api/v9/users/@me/billing/subscriptions", nil, TokenToHeaders(token), true, in.Client)

	if request.Error != nil {
		return false, request.Error
	}

	if !request.Ok {
		return false, fmt.Errorf("could not get nitro subscriptions, Status Code: %v, Body: %v", request.StatusCode, string(request.Body))
	}

	var Response CheckNitro

	if err := json.NewDecoder(bytes.NewBuffer(request.Body)).Decode(&Response); err != nil {
		return false, err
	}

	if len(Response) <= 0 {
		return false, nil
	}

	nitroExpiry, err := time.Parse(time.RFC3339, Response[0].CurrentPeriodEnd)

	if err != nil {
		return false, err
	}

	in.Reason = "Nitro Expiry"

	daysTillExpiry := uint(time.Until(nitroExpiry).Hours() / 24)

	return (daysTillExpiry - threshold) > 0, nil
}

func (in *Client) CheckTokenAge(token string, minimum time.Time) (bool, error) {
	UserID, err := base64.StdEncoding.DecodeString(strings.Split(token, ".")[0])

	if err != nil {
		return false, err
	}

	creationDate := GetUserCreatedDate(string(UserID))

	return creationDate.Before(minimum), nil
}

func (in *Client) WithFlagCheck(token string) (bool, error) {
	var SpammerBit uint8 = 20

	Response, err := in._GetTokenInformation(token)

	if err != nil {
		return false, err
	}

	in.Reason = "Flagged"

	return (int(Response.Flags) & (1 << SpammerBit)) != 0, nil
}

func (in *Client) WithSubCheck(token string) (bool, error) {
	body, err := in._GetSubStatus(token)

	if err != nil {
		return false, err
	}

	in.Reason = "Previous Nitro"

	return strings.Contains(body, "purchased_flags"), nil
}

func (in *Client) WithNotSubCheck(token string) (bool, error) {
	body, err := in._GetSubStatus(token)

	if err != nil {
		return false, err
	}

	in.Reason = "No Previous Nitro"

	return !strings.Contains(body, "purchased_flags"), nil
}
