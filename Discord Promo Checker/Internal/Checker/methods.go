package checker

import (
	"errors"
	"net/http"
	"strings"
	"time"

	client "github.com/Aran404/Token-Checker/Internal/Client"
)

func ValidatePromo(promo string) string {
	if strings.Contains(promo, "promos.discord.gg/") {
		return strings.Split(promo, "discord.gg/")[1]
	} else if strings.Contains(promo, "promotions/") {
		return strings.Split(promo, "promotions/")[1]
	} else if strings.Contains(promo, "discord.gift/") {
		return strings.Split(promo, "discord.gift/")[1]
	}

	return ""
}

func (in *Client) SetSession() error {
	response := client.Request("GET", "https://discord.com/login", nil, client.NoHeaders, true, in.Client)

	if response.Error != nil {
		return response.Error
	}

	return nil
}

func (in *Client) HandleResponse(resp *client.RequestResponse) (r *Response) {
	r = new(Response)

	if resp.StatusCode == http.StatusNotFound {
		r.IsInvalid = true
		return
	}

	if resp.StatusCode == http.StatusTooManyRequests {
		r.Error = errors.New("ratelimited")
		return
	}

	r.IsValid = resp.Json["uses"].(float64) == 0

	if !r.IsValid {
		return
	}

	date, err := time.Parse(time.RFC3339Nano, resp.Json["expires_at"].(string))

	if err != nil {
		r.Error = err
		return
	}

	duration := time.Until(date)
	r.Expiry = int(duration.Hours() / 24)
	r.IsThreeMonth = strings.Contains(string(resp.Body), "3 free months")

	return
}

func (in *Client) HandleGiftResponse(resp *client.RequestResponse) (r *GiftResponse) {
	r = new(GiftResponse)

	if resp.StatusCode == http.StatusNotFound {
		r.IsInvalid = true
		return
	}

	if resp.StatusCode == http.StatusTooManyRequests {
		r.Error = errors.New("ratelimited")
		return
	}

	r.IsUsed = resp.Json["uses"].(float64) > 0
	r.IsPromo = strings.Contains(string(resp.Body), "You got 3 months of Nitro") || strings.Contains(string(resp.Body), "You got 1 month of Nitro")

	if r.IsUsed || r.IsPromo {
		return
	}

	nitroType := resp.Json["store_listing"].(map[string]interface{})["sku"].(map[string]interface{})["name"]

	if nitroType == "Nitro Basic" {
		r.IsBasic = true
	}

	date, err := time.Parse(time.RFC3339Nano, resp.Json["expires_at"].(string))

	if err != nil {
		r.Error = err
		return
	}

	duration := time.Until(date)
	r.Expiry = int(duration.Hours() / 24)

	return
}

func (in *Client) Check(promo string, isGift ...bool) (r any) {
	r = new(Response)

	promo = ValidatePromo(promo)

	if promo == "" {
		r.(*Response).Error = errors.New("invalid promo format")
		return
	}

	url := "https://discord.com/api/v9/entitlements/gift-codes/" + promo + "?country_code=CA&with_application=false&with_subscription_plan=true"

	response := client.Request("GET", url, nil, client.NoHeaders, true, in.Client)

	if response.Error != nil {
		r.(*Response).Error = response.Error
		return
	}

	if len(isGift) > 0 {
		return in.HandleGiftResponse(&response)
	} else {
		return in.HandleResponse(&response)
	}
}
