package middleware

import (
	"sync"
	"time"

	tls_client "github.com/bogdanfinn/tls-client"
)

type Instance struct {
}

type Reason struct {
	Valid  bool
	Reason string
	Dump   *TokenDump
}

type Client struct {
	Client tls_client.HttpClient
	Reason string
	Token  string

	SubObj   string
	NitroObj map[string]*CheckNitro
	BoostObj map[string]*CheckBoosts
	InfoObj  map[string]*TokenInformation

	Mutex *sync.Mutex

	Guilds, Friends, DMs []string
}

type StandardResponse []struct {
	ID string `json:"id"`
}

type CheckBoosts []struct {
	ID                       string      `json:"id"`
	SubscriptionID           string      `json:"subscription_id"`
	PremiumGuildSubscription interface{} `json:"premium_guild_subscription"`
	Canceled                 bool        `json:"canceled"`
	CooldownEndsAt           string      `json:"cooldown_ends_at"`
}

type TokenDump struct {
	Info                 *TokenInformation
	Boosts               int32
	NitroExpiry          time.Duration
	DateCreated          time.Time
	Friends, DMs, Guilds int
}

type TokenInformation struct {
	ID          string  `json:"id"`
	Username    string  `json:"username"`
	Avatar      string  `json:"avatar"`
	Discrim     string  `json:"discriminator"`
	Bio         string  `json:"bio"`
	Locale      string  `json:"locale"`
	MFA         bool    `json:"mfa"`
	Email       string  `json:"email"`
	Verified    bool    `json:"verified"`
	Phone       string  `json:"phone"`
	PremiumType int     `json:"premium_type,omitempty"`
	Flags       float64 `json:"flags"`
}

type CheckNitro []struct {
	ID                           string `json:"id"`
	Type                         int    `json:"type"`
	CreatedAt                    string `json:"created_at"`
	CanceledAt                   any    `json:"canceled_at"`
	CurrentPeriodStart           string `json:"current_period_start"`
	CurrentPeriodEnd             string `json:"current_period_end"`
	Status                       int    `json:"status"`
	PaymentSourceID              any    `json:"payment_source_id"`
	PaymentGateway               any    `json:"payment_gateway"`
	PaymentGatewayPlanID         any    `json:"payment_gateway_plan_id"`
	PaymentGatewaySubscriptionID any    `json:"payment_gateway_subscription_id"`
	Items                        []struct {
		ID       string `json:"id"`
		PlanID   string `json:"plan_id"`
		Quantity int    `json:"quantity"`
	} `json:"items"`
	Currency               string `json:"currency"`
	CountryCode            any    `json:"country_code"`
	UserID                 string `json:"user_id"`
	UseStorekitResubscribe bool   `json:"use_storekit_resubscribe"`
	Price                  any    `json:"price"`
}

type Flag func(string) (bool, error)
