package websocket

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	log "github.com/Aran404/Token-Checker/Logger"

	"github.com/gorilla/websocket"
)

func KeepOnline(token string, buildNumber int) string {
	if strings.Contains(token, ":") {
		token = strings.Split(token, ":")[2]
	}

	headers := http.Header{
		"Pragma":                   []string{"no-cache"},
		"Origin":                   []string{"https://discord.com"},
		"Accept-Language":          []string{"en-CA,en-GB;q=0.9,en-US;q=0.8,en;q=0.7"},
		"User-Agent":               []string{"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/117.0.0.0 Safari/537.36"},
		"Cache-Control":            []string{"no-cache"},
		"Sec-WebSocket-Version":    []string{"13"},
		"Sec-WebSocket-Extensions": []string{"permessage-deflate; client_max_window_bits"},
	}

	dialer := websocket.DefaultDialer
	dialer.Subprotocols = []string{"json"}
	dialer.Jar = nil
	dialer.TLSClientConfig = nil
	dialer.HandshakeTimeout = 45 * time.Second
	dialer.WriteBufferSize = 4096
	dialer.ReadBufferSize = 4096

	// Dial the WebSocket with the custom headers
	ws, _, err := dialer.Dial("wss://gateway.discord.gg/?encoding=json&v=9", headers)

	if err != nil {
		log.LogError(err.Error())
		return ""
	}

	auth := map[string]interface{}{
		"op": 2,
		"d": map[string]interface{}{
			"token":        token,
			"capabilities": 16381,
			"properties": map[string]interface{}{
				"os":                       "Windows",
				"browser":                  "Chrome",
				"device":                   "",
				"system_locale":            "en-CA",
				"browser_user_agent":       "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/117.0.0.0 Safari/537.36",
				"browser_version":          "117.0",
				"os_version":               "10",
				"referrer":                 "",
				"referring_domain":         "",
				"referrer_current":         "",
				"referring_domain_current": "",
				"release_channel":          "stable",
				"client_build_number":      buildNumber,
				"client_event_source":      nil,
			},
			"presence": map[string]interface{}{
				"status":     "online",
				"since":      0,
				"activities": []string{},
				"afk":        false,
			},
			"compress": false,
			"client_state": map[string]interface{}{
				"guild_versions":              map[string]interface{}{},
				"highest_last_message_id":     "0",
				"read_state_version":          0,
				"user_guild_settings_version": -1,
				"user_settings_version":       -1,
				"private_channels_version":    "0",
				"api_code_version":            0,
			},
		},
	}

	err = ws.WriteJSON(auth)

	if err != nil {
		log.LogError(err.Error())
		return ""
	}

	heartbeatJSON := map[string]interface{}{
		"op":    1,
		"token": "",
		"d":     nil,
	}

	err = ws.WriteJSON(heartbeatJSON)

	if err != nil {
		log.LogError(err.Error())
		return ""
	}

	for i := 0; i < 60; i++ {
		var resp WebsocketResponse

		_, msg, err := ws.ReadMessage()

		if err != nil {
			log.LogError(err.Error())
			return ""
		}

		if strings.Contains(string(msg), `"d":false`) {
			continue
		}

		if err := json.NewDecoder(bytes.NewBuffer(msg)).Decode(&resp); err != nil {
			log.LogError(err.Error())
			return ""
		}

		if resp.D.SessionID != "" {
			return resp.D.SessionID
		}

		time.Sleep(time.Second)
	}

	return ""
}
