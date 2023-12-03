package sellix

import (
	middleware "Sellix/Core/Middleware"
	"net/http"
)

type Instance struct {
	*middleware.Instance
	Client         *http.Client
	Bearer         string
	SellixMerchant string
	WebhookSecret  string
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

type DumpStockPayload struct {
	Title       string   `json:"title"`
	Price       float64  `json:"price"`
	Description string   `json:"description"`
	Currency    string   `json:"currency"`
	Gateways    []string `json:"gateways"`
	Type        string   `json:"type"`
	Serials     []any    `json:"serials"`
}

type Order struct {
	ID            float64 `json:"id"`
	Uniqid        string  `json:"uniqid"`
	CustomerEmail string  `json:"customer_email"`
	ProductID     string  `json:"product_id"`
	ProductTitle  string  `json:"product_title"`
	CustomFields  struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	} `json:"custom_fields"`
	DeveloperInvoice   bool    `json:"developer_invoice"`
	DeveloperTitle     any     `json:"developer_title"`
	DeveloperWebhook   any     `json:"developer_webhook"`
	DeveloperReturnURL any     `json:"developer_return_url"`
	Status             string  `json:"status"`
	StatusDetails      any     `json:"status_details"`
	VoidDetails        any     `json:"void_details"`
	Discount           float64 `json:"discount"`
	FeePercentage      float64 `json:"fee_percentage"`
	IPInfo             struct {
		Success         bool    `json:"success"`
		Message         string  `json:"message"`
		FraudScore      float64 `json:"fraud_score"`
		CountryCode     string  `json:"country_code"`
		Region          string  `json:"region"`
		City            string  `json:"city"`
		Isp             string  `json:"ISP"`
		Asn             float64 `json:"ASN"`
		OperatingSystem string  `json:"operating_system"`
		Browser         string  `json:"browser"`
		Organization    string  `json:"organization"`
		IsCrawler       bool    `json:"is_crawler"`
		Timezone        string  `json:"timezone"`
		Mobile          bool    `json:"mobile"`
		Host            string  `json:"host"`
		Proxy           bool    `json:"proxy"`
		Vpn             bool    `json:"vpn"`
		Tor             bool    `json:"tor"`
		ActiveVpn       bool    `json:"active_vpn"`
		ActiveTor       bool    `json:"active_tor"`
		DeviceBrand     string  `json:"device_brand"`
		DeviceModel     string  `json:"device_model"`
		RecentAbuse     bool    `json:"recent_abuse"`
		BotStatus       bool    `json:"bot_status"`
		ConnectionType  string  `json:"connection_type"`
		AbuseVelocity   string  `json:"abuse_velocity"`
		ZipCode         string  `json:"zip_code"`
		Latitude        float64 `json:"latitude"`
		Longitude       float64 `json:"longitude"`
		RequestID       string  `json:"request_id"`
	} `json:"ip_info"`
	Serials []string `json:"serials"`
	File    struct {
		ID                float64 `json:"id"`
		Uniqid            string  `json:"uniqid"`
		CloudflareImageID string  `json:"cloudflare_image_id"`
		Storage           any     `json:"storage"`
		Name              string  `json:"name"`
		OriginalName      string  `json:"original_name"`
		Extension         string  `json:"extension"`
		ShopID            float64 `json:"shop_id"`
		Size              float64 `json:"size"`
		CreatedAt         float64 `json:"created_at"`
	} `json:"file"`
	ServiceText     any `json:"service_text"`
	DynamicResponse any `json:"dynamic_response"`
	Webhooks        []struct {
		Uniqid       string  `json:"uniqid"`
		URL          string  `json:"url"`
		Event        string  `json:"event"`
		Retries      float64 `json:"retries"`
		ResponseCode float64 `json:"response_code"`
		CreatedAt    float64 `json:"created_at"`
		Payload      string  `json:"payload"`
		Response     string  `json:"response"`
	} `json:"webhooks"`
	CryptoPayoutTransaction struct {
		ToAddress    string  `json:"to_address"`
		FromAddress  string  `json:"from_address"`
		CryptoAmount float64 `json:"crypto_amount"`
		Hash         string  `json:"hash"`
		CreatedAt    float64 `json:"created_at"`
	} `json:"crypto_payout_transaction"`
	PaypalDispute struct {
		ID        string  `json:"id"`
		InvoiceID string  `json:"invoice_id"`
		ShopID    float64 `json:"shop_id"`
		Reason    string  `json:"reason"`
		Status    string  `json:"status"`
		Outcome   any     `json:"outcome"`
		Messages  []struct {
			PostedBy  string  `json:"posted_by"`
			Content   string  `json:"content"`
			CreatedAt float64 `json:"created_at"`
		} `json:"messages"`
		LifeCycleStage        string  `json:"life_cycle_stage"`
		SellerResponseDueDate float64 `json:"seller_response_due_date"`
		CreatedAt             float64 `json:"created_at"`
		UpdatedAt             float64 `json:"updated_at"`
	} `json:"paypal_dispute"`
	StatusHistory []struct {
		ID        float64 `json:"id"`
		InvoiceID string  `json:"invoice_id"`
		Status    string  `json:"status"`
		Details   string  `json:"details"`
		CreatedAt float64 `json:"created_at"`
	} `json:"status_history"`
	CryptoTransactions []struct {
		CryptoAmount  float64 `json:"crypto_amount"`
		Hash          string  `json:"hash"`
		Confirmations float64 `json:"confirmations"`
		CreatedAt     float64 `json:"created_at"`
		UpdatedAt     float64 `json:"updated_at"`
	} `json:"crypto_transactions"`
	GatewaysAvailable            []string `json:"gateways_available"`
	ShopPaypalCreditCard         bool     `json:"shop_paypal_credit_card"`
	ShopForcePaypalEmailDelivery bool     `json:"shop_force_paypal_email_delivery"`
	Product                      struct {
		ID              float64 `json:"id"`
		Uniqid          string  `json:"uniqid"`
		ShopID          float64 `json:"shop_id"`
		Type            string  `json:"type"`
		Subtype         any     `json:"subtype"`
		Title           string  `json:"title"`
		Currency        string  `json:"currency"`
		Price           float64 `json:"price"`
		PriceDisplay    float64 `json:"price_display"`
		Description     string  `json:"description"`
		ImageAttachment any     `json:"image_attachment"`
		FileAttachment  any     `json:"file_attachment"`
		VolumeDiscounts []struct {
			Type     string  `json:"type"`
			Value    float64 `json:"value"`
			Quantity float64 `json:"quantity"`
		} `json:"volume_discounts"`
		Recurringfloat64erval      string   `json:"recurring_float64erval"`
		Recurringfloat64ervalCount float64  `json:"recurring_float64erval_count"`
		TrialPeriod                float64  `json:"trial_period"`
		PaypalProductID            any      `json:"paypal_product_id"`
		PaypalPlanID               any      `json:"paypal_plan_id"`
		StripePriceID              string   `json:"stripe_price_id"`
		QuantityMin                float64  `json:"quantity_min"`
		QuantityMax                float64  `json:"quantity_max"`
		QuantityWarning            float64  `json:"quantity_warning"`
		Gateways                   []string `json:"gateways"`
		CustomFields               []struct {
			Type        string `json:"type"`
			Name        string `json:"name"`
			Regex       any    `json:"regex"`
			Placeholder any    `json:"placeholder"`
			Default     any    `json:"default"`
			Required    bool   `json:"required"`
		} `json:"custom_fields"`
		CryptoConfirmationsNeeded float64 `json:"crypto_confirmations_needed"`
		MaxRiskLevel              float64 `json:"max_risk_level"`
		BlockVpnProxies           bool    `json:"block_vpn_proxies"`
		DeliveryText              string  `json:"delivery_text"`
		ServiceText               string  `json:"service_text"`
		StockDelimiter            string  `json:"stock_delimiter"`
		Stock                     float64 `json:"stock"`
		DynamicWebhook            any     `json:"dynamic_webhook"`
		SortPriority              float64 `json:"sort_priority"`
		Unlisted                  bool    `json:"unlisted"`
		OnHold                    bool    `json:"on_hold"`
		TermsOfService            any     `json:"terms_of_service"`
		Warranty                  float64 `json:"warranty"`
		WarrantyText              string  `json:"warranty_text"`
		Private                   bool    `json:"private"`
		Name                      string  `json:"name"`
		ImageName                 any     `json:"image_name"`
		ImageStorage              any     `json:"image_storage"`
		CloudflareImageID         string  `json:"cloudflare_image_id"`
		Serials                   []any   `json:"serials"`
		Webhooks                  []any   `json:"webhooks"`
		Feedback                  struct {
			Total    float64 `json:"total"`
			Positive float64 `json:"positive"`
			Neutral  float64 `json:"neutral"`
			Negative float64 `json:"negative"`
		} `json:"feedback"`
		Theme             string  `json:"theme"`
		DarkMode          float64 `json:"dark_mode"`
		AverageScore      float64 `json:"average_score"`
		SoldCount         float64 `json:"sold_count"`
		LexPaymentMethods []any   `json:"lex_payment_methods"`
		CreatedAt         float64 `json:"created_at"`
		UpdatedAt         float64 `json:"updated_at"`
		UpdatedBy         float64 `json:"updated_by"`
	} `json:"product"`
	DayValue  float64 `json:"day_value"`
	Day       string  `json:"day"`
	Month     string  `json:"month"`
	Year      float64 `json:"year"`
	CreatedAt float64 `json:"created_at"`
	UpdatedAt float64 `json:"updated_at"`
	UpdatedBy float64 `json:"updated_by"`
}
