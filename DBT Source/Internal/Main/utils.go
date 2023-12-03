package middleware

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	client "github.com/Aran404/Token-Checker/Internal/Client"
	http "github.com/bogdanfinn/fhttp"
)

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

	userID, err := base64.StdEncoding.DecodeString(strings.Split(token, ".")[0])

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

	parsed, _ := url.Parse("discord.com")

	in.Client.GetCookieJar().SetCookies(parsed, []*http.Cookie{
		{
			Name:  "locale",
			Value: "en-US",
		},
	})

	return nil
}

func (in *Instance) Watermark(name, bio, avatar string) error {
	SetName := func() error {
		payload := strings.NewReader(`{"global_name":"` + name + `"}`)
		url := "https://discord.com/api/v9/users/@me"

		resp := client.Request("PATCH", url, payload, in.GetPostHeaders(), false, in.Client)

		if resp.Error != nil {
			return resp.Error
		}

		if !resp.Ok {
			return fmt.Errorf("Could not change display name, Status Code: %v, Meaning: %v, Body: %v", resp.StatusCode, resp.StatusCodeDefinition, string(resp.Body))
		}

		return nil
	}

	SetBio := func() error {
		payload := strings.NewReader(`{"bio":"` + jsonEscape(bio) + `"}`)
		url := "https://discord.com/api/v9/users/@me/profile"

		resp := client.Request("PATCH", url, payload, in.GetPostHeaders(), false, in.Client)

		if resp.Error != nil {
			return resp.Error
		}

		if !resp.Ok {
			return fmt.Errorf("Could not change bio, Status Code: %v, Meaning: %v, Body: %v", resp.StatusCode, resp.StatusCodeDefinition, string(resp.Body))
		}

		return nil
	}

	SetPfp := func() error {
		payload := strings.NewReader(`{"avatar":"` + avatar + `"}`)
		url := "https://discord.com/api/v9/users/@me"

		resp := client.Request("PATCH", url, payload, in.GetPostHeaders(), false, in.Client)

		if resp.Error != nil {
			return resp.Error
		}

		if !resp.Ok {
			return fmt.Errorf("Could not change pfp, Status Code: %v, Meaning: %v, Body: %v", resp.StatusCode, resp.StatusCodeDefinition, string(resp.Body))
		}

		return nil
	}

	if name != "" {
		if err := SetName(); err != nil {
			return err
		}
	}

	if bio != "" {
		if err := SetBio(); err != nil {
			return err
		}
	}

	if avatar != "" {
		if err := SetPfp(); err != nil {
			return err
		}
	}

	return nil
}

func (in *Instance) CheckToken() (bool, error) {
	request := client.Request("GET", "https://discord.com/api/v9/users/@me/guilds", nil, map[string]string{"authorization": in.Token}, true, in.Client)

	if request.Error != nil {
		return false, request.Error
	}

	return request.StatusCode == 403 || request.StatusCode == 401, nil
}

func jsonEscape(i string) string {
	b, err := json.Marshal(i)
	if err != nil {
		panic(err)
	}
	s := string(b)
	return s[1 : len(s)-1]
}
