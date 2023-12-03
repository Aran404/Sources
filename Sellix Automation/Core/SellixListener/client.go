package sellix

import (
	log "Sellix/Core/Log"
	"net/http"
	"time"
)

func NewSellixClient(Bearer, SellixMerchant, WebhookSecret string) *Instance {
	return &Instance{
		Client:         &http.Client{Timeout: 180 * time.Second},
		Bearer:         Bearer,
		SellixMerchant: SellixMerchant,
		WebhookSecret:  WebhookSecret,
	}
}

func (in *Instance) NewServer(port string) {
	http.HandleFunc("/listener", in.Listener)

	if err := http.ListenAndServe(":3433", nil); err != nil {
		log.LogPanic(log.GetStackTrace(), "Could not serve port 3433. Error: %v", err)
	}
}
