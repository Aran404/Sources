package websocket

type WebsocketResponse struct {
	D struct {
		SessionID string `json:"session_id,omitempty"`
	} `json:"d,omitempty"`
}
