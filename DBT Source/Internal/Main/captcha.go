package middleware

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	c "github.com/Aran404/Token-Checker/Internal/Captcha"
	client "github.com/Aran404/Token-Checker/Internal/Client"
	log "github.com/Aran404/Token-Checker/Logger"
)

func (in *Instance) SolveCaptcha(sitekey, rqdata, proxy, service, apiKey string) (string, error) {
	switch strings.ToLower(service) {
	case "capmonster":
		return c.Capmonster(apiKey, strings.Split(proxy, "@")[1], strings.Split(proxy, "@")[0], sitekey, rqdata)
	case "capsolver":
		return c.Captcha(apiKey, strings.Split(proxy, "@")[1], strings.Split(proxy, "@")[0], sitekey, rqdata)
	case "hcoptcha":
		return c.Hcoptcha(apiKey, strings.Split(proxy, "@")[1], strings.Split(proxy, "@")[0], sitekey, rqdata)
	default:
		return "", errors.New(service + " not supported.")
	}
}

func (in *Instance) HandleCaptcha(response []byte) error {
	if in.Proxy == "" {
		return errors.New("Captcha solving requires proxy.")
	}

	var Resp *CaptchaResponse

	if err := json.NewDecoder(bytes.NewBuffer(response)).Decode(&Resp); err != nil {
		return err
	}

	token, err := in.SolveCaptcha(Resp.CaptchaSitekey, Resp.CaptchaRqdata, in.Proxy, in.CaptchaService, in.ApiKey)

	if err != nil {
		return err
	}

	url := `https://discord.com/api/v9/invites/` + in.Invite
	payload := strings.NewReader(`{"session_id":"` + in.SessionID + `"}`)

	resp := client.Request("POST", url, payload, in.CaptchaHeaders(in.BuildContextHeader(), Resp.CaptchaRqtoken, token), false, in.Client)

	if resp.Error != nil {
		return resp.Error
	}

	if !resp.Ok {
		if strings.Contains(string(resp.Body), "Unknown Message") && in.Retries < 3 {
			log.LogError("Unknown Message, Retrying -> %v", in.Token)
			in.Retries++
			in.JoinServer()
		}

		if strings.Contains(string(resp.Body), "captcha") && in.Retries < 3 {
			log.LogError("Captcha did not go through, Retrying -> %v", in.Token)
			in.Retries++

			return in.HandleCaptcha(resp.Body)
		}

		return fmt.Errorf("Could not join server, Status Code: %v, Body: %v", resp.StatusCode, string(resp.Body))
	}

	return nil

}
