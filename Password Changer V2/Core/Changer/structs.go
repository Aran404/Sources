package changer

import (
	client "Telegram/Core/Client"
	"errors"

	http "github.com/bogdanfinn/fhttp"
)

type Instance struct {
	*client.Client
	Token         string
	ApiKey        string
	Proxy         string
	OldPassword   string
	NewPassword   string
	UserAgent     string
	BuildNumber   string
	SuperProperty string
}

var (
	PasswordChangeHeaders = http.Header{
		"authority":            {"discord.com"},
		"accept":               {"*/*"},
		"accept-encoding":      {"gzip, deflate, br"},
		"accept-language":      {"en-US"},
		"authorization":        {""},
		"content-type":         {"application/json"},
		"origin":               {"https://discord.com"},
		"referer":              {"ttps://discord.com/channels/@me"},
		"sec-ch-ua":            {`"Not?A_Brand";v="8", "Chromium";v="108"`},
		"sec-ch-ua-mobile":     {"?0"},
		"sec-ch-ua-platform":   {`"Windows"`},
		"sec-fetch-dest":       {"empty"},
		"sec-fetch-mode":       {"cors"},
		"sec-fetch-site":       {"same-origin"},
		"user-agent":           {"Mozilla/5.0 (Windows NT 10.0; WOW64) AppleWebKit/537.36 (KHTML, like Gecko) discord/1.0.9020 Chrome/108.0.5359.215 Electron/22.3.26 Safari/537.36"},
		"x-context-properties": {"eyJsb2NhdGlvbiI6IkpvaW4gR3VpbGQiLCJsb2NhdGlvbl9ndWlsZF9pZCI6IjExMTkzMjQzMjM0NTk2NDE0MTciLCJsb2NhdGlvbl9jaGFubmVsX2lkIjoiMTExOTMyNDMyNDEzOTEwNjM2NyIsImxvY2F0aW9uX2NoYW5uZWxfdHlwZSI6MH0="},
		"x-debug-options":      {"bugReporterEnabled"},
		"x-discord-locale":     {"en-US"},
		"x-discord-timezone":   {"America/Toronto"},
		"x-super-properties":   {""},
		http.HeaderOrderKey: {
			"authority",
			"accept",
			"accept-language",
			"authorization",
			"content-type",
			"origin",
			"referer",
			"sec-ch-ua",
			"sec-ch-ua-mobile",
			"sec-ch-ua-platform",
			"sec-fetch-dest",
			"sec-fetch-mode",
			"sec-fetch-site",
			"user-agent",
			"x-context-properties",
			"x-debug-options",
			"x-discord-locale",
			"x-discord-timezone",
			"x-super-properties",
		},
	}

	ErrorInvalidPassword error = errors.New("invalid password")
)
