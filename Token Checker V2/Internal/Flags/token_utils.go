package middleware

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	client "github.com/Aran404/Token-Checker/Internal/Client"
)

var (
	TokenToHeaders = func(token string) map[string]string {
		return map[string]string{"authorization": token}
	}
)

func WithMutex(f func()) {
	Mutex.Lock()
	f()
	Mutex.Unlock()
}

func (in *Client) _GetTokenInformation(token string) (*TokenInformation, error) {
	var (
		Response *TokenInformation
		Err      error
	)

	for n, v := range in.InfoObj {
		if n == token {
			Response = v
		}
	}

	if Response == nil {
		Response, Err = in.GetTokenInformation(token)

		if Err != nil {
			return nil, Err
		}

		in.Mutex.Lock()
		in.InfoObj[token] = Response
		in.Mutex.Unlock()
	}

	return Response, nil
}

func (in *Client) _GetSubStatus(token string) (string, error) {
	var (
		Body string = in.SubObj
		err  error
	)

	if Body == "" {
		Body, err = in.GetSubStatus(token)

		if err != nil {
			return "", err
		}
	}

	return Body, nil
}

func (in *Client) _GetBoosts(token string) (*CheckBoosts, error) {
	var (
		Response *CheckBoosts
		Err      error
	)

	for n, v := range in.BoostObj {
		if n == token {
			Response = v
		}
	}

	if Response == nil {
		Response, Err = in.GetBoosts(token)

		if Err != nil {
			return nil, Err
		}

		in.Mutex.Lock()
		in.BoostObj[token] = Response
		in.Mutex.Unlock()
	}

	return Response, nil
}

func (in *Client) _GetNitroSub(token string) (*CheckNitro, error) {
	var (
		Response *CheckNitro
		Err      error
	)

	for n, v := range in.NitroObj {
		if n == token {
			Response = v
		}
	}

	if Response == nil {
		Response, Err = in.GetNitro(token)

		if Err != nil {
			return nil, Err
		}

		in.Mutex.Lock()
		in.NitroObj[token] = Response
		in.Mutex.Unlock()
	}

	return Response, nil
}

func (in *Client) GetNitro(token string) (*CheckNitro, error) {
	request := client.Request("GET", "https://discord.com/api/v9/users/@me/billing/subscriptions", nil, TokenToHeaders(token), true, in.Client)

	if request.Error != nil {
		return nil, request.Error
	}

	if !request.Ok {
		return nil, fmt.Errorf("could not get nitro subscriptions, Status Code: %v, Body: %v", request.StatusCode, string(request.Body))
	}

	var Response CheckNitro

	if err := json.NewDecoder(bytes.NewBuffer(request.Body)).Decode(&Response); err != nil {
		return nil, err
	}

	return &Response, nil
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

func GetID(token string) string {
	userID, _ := base64.StdEncoding.DecodeString(addPadding(strings.Split(token, ".")[0]))

	return string(userID)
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

func (in *Client) GetBoosts(token string) (*CheckBoosts, error) {
	url := `https://discord.com/api/v9/users/@me/guilds/premium/subscription-slots`
	request := client.Request("GET", url, nil, TokenToHeaders(token), true, in.Client)

	if request.Error != nil {
		return nil, request.Error
	}

	if !request.Ok {
		return nil, fmt.Errorf("could not get boosts, Status Code: %v, Body: %v", request.StatusCode, string(request.Body))
	}

	var Response *CheckBoosts

	if err := json.NewDecoder(bytes.NewBuffer(request.Body)).Decode(&Response); err != nil {
		return nil, err
	}

	return Response, nil
}

func (in *Client) GetTokenInformation(token string) (*TokenInformation, error) {
	url := `https://discord.com/api/v9/users/@me`

	request := client.Request("GET", url, nil, TokenToHeaders(token), true, in.Client)

	if request.Error != nil {
		return nil, request.Error
	}

	if !request.Ok {
		return nil, fmt.Errorf("could not get @me, Status Code: %v, Body: %v", request.StatusCode, string(request.Body))
	}

	var Response *TokenInformation

	if err := json.NewDecoder(bytes.NewBuffer(request.Body)).Decode(&Response); err != nil {
		return nil, err
	}

	return Response, nil
}

func (in *Client) GetSubStatus(token string) (string, error) {
	resp := client.Request("GET", "https://discord.com/api/v9/users/@me?with_analytics_token=true", nil, TokenToHeaders(token), true, in.Client)

	if resp.Error != nil {
		return "", resp.Error
	}

	if !resp.Ok {
		return "", fmt.Errorf("could not check token, Status Code: %v", resp.StatusCode)
	}

	return string(resp.Body), nil
}

func (in *Client) SetSession() error {
	response := client.Request("GET", "https://discord.com/login", nil, client.NoHeaders, true, in.Client)

	if response.Error != nil {
		return response.Error
	}

	return nil
}

func GetUserCreatedDate(id string) time.Time {
	parsed, err := strconv.ParseInt(id, 10, 64)

	if err != nil {
		return time.Time{}
	}

	snowflake := (parsed >> 22) + 1420070400000

	timeCreated := time.Unix(0, snowflake*int64(time.Millisecond))

	return timeCreated
}
