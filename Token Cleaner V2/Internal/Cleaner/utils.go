package middleware

import (
	"encoding/base64"
	"io"
	"strconv"
	"strings"

	client "github.com/Aran404/Token-Checker/Internal/Client"
)

func (in *Instance) Headers() map[string]string {
	return map[string]string{
		`authority`:          `discord.com`,
		`accept`:             `*/*`,
		`accept-language`:    `en-US`,
		`authorization`:      in.Token,
		`origin`:             `https://discord.com`,
		`sec-ch-ua`:          `"Not?A_Brand";v="8", "Chromium";v="108"`,
		`sec-ch-ua-mobile`:   `?0`,
		`sec-ch-ua-platform`: `"Windows"`,
		`sec-fetch-dest`:     `empty`,
		`sec-fetch-mode`:     `cors`,
		`sec-fetch-site`:     `same-origin`,
		`user-agent`:         `Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/108.0.0.0 Safari/537.36`,
		`x-debug-options`:    `bugReporterEnabled`,
		`x-discord-locale`:   `en-US`,
		`x-discord-timezone`: `America/Toronto`,
		`x-super-properties`: in.SuperProperty,
	}
}

func addPadding(s string) string {
	padding := "="
	switch len(s) % 4 {
	case 1:
		return s + strings.Repeat(padding, 3)
	case 2:
		return s + strings.Repeat(padding, 2)
	case 3:
		return s + padding
	default:
		return s
	}
}

func IsToken(token string) bool {
	if strings.Contains(token, ":") {
		token = strings.Split(token, ":")[2]
	}

	var DotCount int32

	for _, l := range token {
		if string(l) == "." {
			DotCount++
		}
	}

	if DotCount != 2 {
		return false
	}

	userID, err := base64.StdEncoding.DecodeString(addPadding(strings.Split(token, ".")[0]))

	if err != nil {
		return false
	}

	_, err = strconv.Atoi(string(userID))

	return err == nil
}

func (in *Instance) SetSession() error {
	response := client.Request("GET", "https://discord.com/login", nil, client.NoHeaders, true, in.Client)

	if response.Error != nil {
		return response.Error
	}

	return nil
}

func (in *Instance) AuthedRequest(method, url string, body io.Reader) client.RequestResponse {
	header := in.Headers()

	if body != nil {
		header["content-type"] = "application/json"
	}

	return client.Request(method, url, body, header, false, in.Client)
}

func (in *Instance) CheckToken() (bool, error) {
	request := in.AuthedRequest("GET", "https://discord.com/api/v9/users/@me/relationships", nil)

	if request.Error != nil {
		return false, request.Error
	}

	return request.StatusCode == 403 || request.StatusCode == 401, nil
}
