package server

import middleware "Sellix/Core/Middleware"

func NewListener(secret, bearer, merchant string) *Listener {
	handler := middleware.NewInstance(bearer, merchant, secret)

	return &Listener{
		Instance:      handler,
		WebhookSecret: secret,
	}
}
