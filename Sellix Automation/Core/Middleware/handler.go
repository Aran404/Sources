package middleware

import (
	types "Sellix/Core/Types"
	"time"
)

func SetStockHandler() {
	instance := NewInstance(types.Cfg.Sellix.Bearer, types.Cfg.Sellix.XMerchant, types.Cfg.Sellix.WebhookSecret)

	ticker := time.NewTicker(time.Duration(types.Cfg.DelayBetweenChecks) * time.Second)

	for {
		instance.CheckAllProducts(types.AllProducts)

		<-ticker.C
	}
}
