package middleware

import (
	tls_client "github.com/bogdanfinn/tls-client"
)

type Instance struct {
	Client    tls_client.HttpClient
	Token     string
	Invite    string
	SessionID string

	ServerType string
	ServerID   string
	ChannelID  string

	BoostIDs []string

	Proxy          string
	Retries        int
	CaptchaService string
	ApiKey         string
}

type Server struct {
	Type    int    `json:"type"`
	GuildID string `json:"guild_id"`
	Channel struct {
		ID   string `json:"id"`
		Type int    `json:"type"`
		Name string `json:"name"`
	} `json:"channel"`
}

type CheckBoostsResponse []struct {
	ID                       string      `json:"id"`
	SubscriptionID           string      `json:"subscription_id"`
	PremiumGuildSubscription interface{} `json:"premium_guild_subscription"`
	Canceled                 bool        `json:"canceled"`
	CooldownEndsAt           interface{} `json:"cooldown_ends_at"`
}

type CaptchaResponse struct {
	CaptchaKey     []string `json:"captcha_key"`
	CaptchaSitekey string   `json:"captcha_sitekey"`
	CaptchaService string   `json:"captcha_service"`
	CaptchaRqdata  string   `json:"captcha_rqdata"`
	CaptchaRqtoken string   `json:"captcha_rqtoken"`
}
