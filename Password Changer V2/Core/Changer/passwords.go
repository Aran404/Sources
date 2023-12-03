package changer

import (
	client "Telegram/Core/Client"
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	http "github.com/bogdanfinn/fhttp"
)

func (in *Instance) ChangePassword() (string, error) {
	url := `https://discord.com/api/v9/invites/CF5Qhr64`

	Headers := make(http.Header)

	for key, value := range PasswordChangeHeaders {
		Headers[key] = value
	}

	Headers["authorization"] = []string{in.Token}
	Headers["x-super-properties"] = []string{in.SuperProperty}

	encoded, err := json.Marshal(map[string]string{"session_id": "9d2221a172276e4dce7d30ec09357296"})

	if err != nil {
		return "", err
	}

	fmt.Println(Headers)
	fmt.Println(in.Client.GetCookieJar().GetAllCookies())

	request := client.Request("POST", url, bytes.NewBuffer(encoded), client.NoHeaders, false, in.Client, Headers)

	if request.Error != nil {
		return "", request.Error
	}

	fmt.Println(request.StatusCode)

	if !request.Ok {
		if strings.Contains(string(request.Body), "PASSWORD_DOES_NOT_MATCH") {
			return "", ErrorInvalidPassword
		}

		return "", fmt.Errorf("could not change password, Status Code: %v, Body: %v", request.StatusCode, string(request.Body))
	}

	return request.Json["token"].(string), nil
}
