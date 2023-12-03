package generator

import (
	client "Telegram/Core/Client"
	"fmt"
	"net/url"
	"strings"
)

func (in *Instance) GetSignup() error {
	url := `https://store.steampowered.com/join`

	request := client.Request("GET", url, nil, JoinHeaders, false, *in.Client)

	if request.Error != nil {
		return request.Error
	}

	if !request.Ok {
		return fmt.Errorf("could not get signup, Status Code: %v", request.StatusCode)
	}

	in.InitID = ParseHtmlString(request.Body, "init_id")

	return nil
}

func (in *Instance) RefreshCaptcha() error {
	url := `https://store.steampowered.com/join/refreshcaptcha/`

	request := client.Request("POST", url, strings.NewReader(`count=1`), RefreshHeader, true, *in.Client)

	if request.Error != nil {
		return request.Error
	}

	if !request.Ok {
		return fmt.Errorf("could not refresh captcha, Status Code: %v", request.StatusCode)
	}

	in.GID = ParseJsonString(request.Body, "gid")
	in.SValue = ParseJsonString(request.Body, "s")

	return nil
}

func (in *Instance) SubmitEmail() error {
	uri := `https://store.steampowered.com/join/ajaxverifyemail`

	resp, err := in.SolveVisibleCaptcha(in.SValue)

	if err != nil {
		return err
	}

	payload := url.Values{}

	for k, v := range map[string]string{
		"email":        in.Email,
		"captchagid":   in.GID,
		"captcha_text": resp.CaptchaKey,
		"elang":        "0",
		"init_id":      in.InitID,
	} {
		payload.Add(k, v)
	}
	request := client.Request("POST", uri, strings.NewReader(payload.Encode()), SubmitHeaders, false, *in.Client)

	if request.Error != nil {
		return request.Error
	}

	if !request.Ok || strings.Contains(string(request.Body), `"success":"101"`) {
		return fmt.Errorf("could not submit email, Status Code: %v, Body: %v", request.StatusCode, string(request.Body))
	}

	in.SessionID = ParseJsonString(request.Body, "sessionid")

	return nil
}

func (in *Instance) WaitForEmailVerifiedFlag() error {
	url := `https://store.steampowered.com/join/ajaxcheckemailverified`
	payload := strings.NewReader(`creationid=` + in.SessionID)

	request := client.Request("POST", url, payload, CommonPayloadHeaders, true, *in.Client)

	if request.Error != nil {
		return request.Error
	}

	if !request.Ok {
		return fmt.Errorf("could not wait for email, Status Code: %v", request.StatusCode)
	}

	fmt.Println(string(request.Body))
	// if strings.Split(strings.Split(string(request.Body), `success":`)[1], ",")[0] == "1" {
	// 	return nil
	// }

	<-WaitForEmailTicker.C

	if in.Ticker == 120 {
		return ErrorEmailTimeout
	}

	in.Ticker++

	return in.WaitForEmailVerifiedFlag()
}

func (in *Instance) SendVerificationEmail() error {
	if err := in.GetSignup(); err != nil {
		return err
	}

	if err := in.RefreshCaptcha(); err != nil {
		return err
	}

	if err := in.SubmitEmail(); err != nil {
		return err
	}

	return nil
}

func (in *Instance) VerifyEmail(link string) error {
	fmt.Println(link)

	request := client.Request("GET", link, nil, client.NoHeaders, true, *in.Client)

	if request.Error != nil {
		return request.Error
	}

	if !request.Ok {
		return fmt.Errorf("could not verify email, Status Code: %v", request.StatusCode)
	}

	return nil
}
