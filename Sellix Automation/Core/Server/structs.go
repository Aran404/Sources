package server

import middleware "Sellix/Core/Middleware"

type Listener struct {
	*middleware.Instance
	WebhookSecret string
}
