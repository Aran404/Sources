package middleware

import (
	sellix "Sellix/Core/SellixAPI"
	"sync"

	tls_client "github.com/bogdanfinn/tls-client"
)

type Instance struct {
	Sellix *sellix.Instance
}

type Reason struct {
	Valid  bool
	Reason string
}

type Client struct {
	Client   tls_client.HttpClient
	Reason   string
	Token    string
	BoostObj map[string]*CheckBoosts
	InfoObj  map[string]*TokenInformation
	SubObj   string
	Sellix   *sellix.Instance
	Mutex    *sync.Mutex
}

type CheckBoosts []struct {
	ID                       string      `json:"id"`
	SubscriptionID           string      `json:"subscription_id"`
	PremiumGuildSubscription interface{} `json:"premium_guild_subscription"`
	Canceled                 bool        `json:"canceled"`
	CooldownEndsAt           string      `json:"cooldown_ends_at"`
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

type ProductObj struct {
	ID              int     `json:"id"`
	Uniqid          string  `json:"uniqid"`
	ShopID          int     `json:"shop_id"`
	Type            string  `json:"type"`
	Subtype         any     `json:"subtype"`
	Title           string  `json:"title"`
	Currency        string  `json:"currency"`
	Price           int     `json:"price"`
	PriceDisplay    float64 `json:"price_display"`
	Description     string  `json:"description"`
	ImageAttachment any     `json:"image_attachment"`
	FileAttachment  any     `json:"file_attachment"`
	PriceVariants   []struct {
		Price       int    `json:"price"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Stock       int    `json:"stock"`
	} `json:"price_variants"`
	VolumeDiscounts []struct {
		Type     string `json:"type"`
		Value    int    `json:"value"`
		Quantity int    `json:"quantity"`
	} `json:"volume_discounts"`
	RecurringInterval      string   `json:"recurring_interval"`
	RecurringIntervalCount int      `json:"recurring_interval_count"`
	TrialPeriod            int      `json:"trial_period"`
	PaypalProductID        any      `json:"paypal_product_id"`
	PaypalPlanID           any      `json:"paypal_plan_id"`
	StripePriceID          string   `json:"stripe_price_id"`
	QuantityMin            int      `json:"quantity_min"`
	QuantityMax            int      `json:"quantity_max"`
	QuantityWarning        int      `json:"quantity_warning"`
	Gateways               []string `json:"gateways"`
	CustomFields           []struct {
		Type        string `json:"type"`
		Name        string `json:"name"`
		Regex       any    `json:"regex"`
		Placeholder any    `json:"placeholder"`
		Default     any    `json:"default"`
		Required    bool   `json:"required"`
	} `json:"custom_fields"`
	CryptoConfirmationsNeeded int    `json:"crypto_confirmations_needed"`
	MaxRiskLevel              int    `json:"max_risk_level"`
	BlockVpnProxies           bool   `json:"block_vpn_proxies"`
	DeliveryText              string `json:"delivery_text"`
	ServiceText               string `json:"service_text"`
	StockDelimiter            string `json:"stock_delimiter"`
	Stock                     int    `json:"stock"`
	DynamicWebhook            any    `json:"dynamic_webhook"`
	SortPriority              int    `json:"sort_priority"`
	Unlisted                  bool   `json:"unlisted"`
	OnHold                    bool   `json:"on_hold"`
	TermsOfService            any    `json:"terms_of_service"`
	Warranty                  int    `json:"warranty"`
	WarrantyText              string `json:"warranty_text"`
	Private                   bool   `json:"private"`
	Name                      string `json:"name"`
	ImageName                 any    `json:"image_name"`
	ImageStorage              any    `json:"image_storage"`
	CloudflareImageID         string `json:"cloudflare_image_id"`
	Serials                   []any  `json:"serials"`
	Webhooks                  []any  `json:"webhooks"`
	Feedback                  struct {
		Total    int `json:"total"`
		Positive int `json:"positive"`
		Neutral  int `json:"neutral"`
		Negative int `json:"negative"`
	} `json:"feedback"`
	YoutubeLink       string  `json:"youtube_link"`
	WatermarkEnabled  bool    `json:"watermark_enabled"`
	WatermarkText     string  `json:"watermark_text"`
	RedirectLink      string  `json:"redirect_link"`
	Theme             string  `json:"theme"`
	DarkMode          int     `json:"dark_mode"`
	AverageScore      float64 `json:"average_score"`
	SoldCount         int     `json:"sold_count"`
	LexPaymentMethods []any   `json:"lex_payment_methods"`
	CreatedAt         int64   `json:"created_at"`
	UpdatedAt         int64   `json:"updated_at"`
	UpdatedBy         int     `json:"updated_by"`
}

type Flag func(string) (bool, error)
