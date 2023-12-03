package middleware

import (
	"encoding/base64"
	"strings"
	"time"

	client "github.com/Aran404/Token-Checker/Internal/Client"
)

func (in *Client) WithNitroCheck(token string) (bool, error) {
	Response, err := in.HasNitro(token)

	if err != nil {
		return false, err
	}

	in.Reason = "No Nitro"

	if Response {
		WithMutex(func() { Stats.Nitro = append(Stats.Nitro, token) })
	}

	return Response, nil
}

func (in *Client) GetBoostsCount(token string) (int32, error) {
	var FreeBoosts int32

	Response, err := in._GetBoosts(token)

	if err != nil {
		return -1, err
	}

	for _, k := range *Response {
		if !k.Canceled && k.CooldownEndsAt == "null" {
			FreeBoosts++
		}

		if k.CooldownEndsAt != "null" {
			cooldown, err := time.Parse(time.RFC3339, k.CooldownEndsAt)

			if err != nil {
				return -1, err
			}

			in.Reason = "Nitro Expiry"

			if cooldown.Before(time.Now()) {
				FreeBoosts++
			}
		}
	}

	return FreeBoosts, nil
}

func (in *Client) WithBoostsCheck(token string) (bool, error) {
	FreeBoosts, err := in.GetBoostsCount(token)

	if err != nil {
		return false, err
	}

	in.Reason = "Insufficient Boosts"

	if FreeBoosts == 2 {
		WithMutex(func() { Stats.TwoBoostsAvailable = append(Stats.TwoBoostsAvailable, token) })
	}

	return FreeBoosts == 2, nil
}

func (in *Client) WithLockCheck(token string) (bool, error) {
	request := client.Request("GET", "https://discord.com/api/v9/users/@me/relationships", nil, TokenToHeaders(token), true, in.Client)

	if request.Error != nil {
		return false, request.Error
	}

	in.Reason = "Locked"

	if request.StatusCode == 403 {
		WithMutex(func() { Stats.Locked = append(Stats.Locked, token) })
	}

	return request.StatusCode == 403, nil
}

func (in *Client) WithInvalidCheck(token string) (bool, error) {
	request := client.Request("GET", "https://discord.com/api/v9/users/@me/relationships", nil, TokenToHeaders(token), true, in.Client)

	if request.Error != nil {
		return false, request.Error
	}

	in.Reason = "Invalid"

	if request.StatusCode == 401 {
		WithMutex(func() { Stats.Invalid = append(Stats.Invalid, token) })
	}

	return request.StatusCode == 401, nil
}

func (in *Client) WithEVCheck(token string) (bool, error) {
	Response, err := in._GetTokenInformation(token)

	if err != nil {
		return false, err
	}

	in.Reason = "Not Email Verified"

	if Response.Email != "" {
		WithMutex(func() { Stats.EV = append(Stats.EV, token) })
	}

	return Response.Email != "", nil
}

func (in *Client) WithPVCheck(token string) (bool, error) {
	Response, err := in._GetTokenInformation(token)

	if err != nil {
		return false, err
	}

	in.Reason = "Not Phone Verified"

	if Response.Phone != "" {
		WithMutex(func() { Stats.PV = append(Stats.PV, token) })
	}

	return Response.Phone != "", nil
}

func (in *Client) HasNitro(token string) (bool, error) {
	Response, err := in._GetNitroSub(token)

	if err != nil {
		return false, err
	}

	return len(*Response) != 0, nil
}

func (in *Client) GetNitroExpiry(token string) (time.Duration, error) {
	response, err := in._GetNitroSub(token)

	if err != nil {
		return -1, err
	}

	Response := *response

	if len(Response) <= 0 {
		return -1, nil
	}

	nitroExpiry, err := time.Parse(time.RFC3339, Response[0].CurrentPeriodEnd)

	if err != nil {
		return -1, err
	}

	return time.Until(nitroExpiry), nil
}

func (in *Client) CheckNitroExpiry(token string, threshold uint) (bool, error) {
	nitroExpiry, err := in.GetNitroExpiry(token)

	if err != nil {
		return false, err
	}

	daysTillExpiry := uint(nitroExpiry.Hours() / 24)

	if (daysTillExpiry - threshold) > 0 {
		WithMutex(func() { Stats.NitroExpiry = append(Stats.NitroExpiry, token) })
	}

	return (daysTillExpiry - threshold) > 0, nil
}

func (in *Client) CheckTokenAge(token string, minimum time.Time) (bool, error) {
	UserID, err := base64.StdEncoding.DecodeString(strings.Split(token, ".")[0])

	if err != nil {
		return false, err
	}

	creationDate := GetUserCreatedDate(string(UserID))

	if creationDate.Before(minimum) {
		WithMutex(func() { Stats.Age = append(Stats.Age, token) })
	}

	return creationDate.Before(minimum), nil
}

func (in *Client) WithFlagCheck(token string) (bool, error) {
	var SpammerBit uint8 = 20

	Response, err := in._GetTokenInformation(token)

	if err != nil {
		return false, err
	}

	in.Reason = "Flagged"

	if (int(Response.Flags) & (1 << SpammerBit)) == 0 {
		WithMutex(func() { Stats.Flagged = append(Stats.Flagged, token) })
	}

	return (int(Response.Flags) & (1 << SpammerBit)) != 0, nil
}

func (in *Client) WithSubCheck(token string) (bool, error) {
	body, err := in._GetSubStatus(token)

	if err != nil {
		return false, err
	}

	in.Reason = "Previous Nitro"

	if strings.Contains(body, "purchased_flags") {
		WithMutex(func() { Stats.Subbed = append(Stats.Subbed, token) })
	}

	return strings.Contains(body, "purchased_flags"), nil
}

func (in *Client) WithNotSubCheck(token string) (bool, error) {
	body, err := in._GetSubStatus(token)

	if err != nil {
		return false, err
	}

	in.Reason = "No Previous Nitro"

	if !strings.Contains(body, "purchased_flags") {
		WithMutex(func() { Stats.NonSubbed = append(Stats.NonSubbed, token) })
	}

	return !strings.Contains(body, "purchased_flags"), nil
}
