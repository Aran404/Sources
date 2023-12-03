package generator

import (
	client "Telegram/Core/Client"
	hotmailbox "Telegram/Core/Hotmailbox"
	"fmt"
	"net/url"
	"strings"
	"time"
)

func (in *Instance) CreateAccount() error {
	time.Sleep(time.Minute)
	fmt.Println(in.DisplayName, in.Password, in.SessionID)
	uri := `https://store.steampowered.com/join/createaccount/`

	in.CheckInstanceFields()

	payload := url.Values{}

	for k, v := range map[string]string{
		"accountname":        in.DisplayName + ".",
		"password":           in.Password,
		"count":              fmt.Sprint(len(in.DisplayName)),
		"lt":                 "0",
		"creation_sessionid": in.SessionID,
		"embedded_appid":     "0",
	} {
		payload.Add(k, v)
	}

	fmt.Println(payload.Encode())

	request := client.Request("POST", uri, strings.NewReader(payload.Encode()), CommonPayloadHeaders, true, *in.Client)

	if request.Error != nil {
		return request.Error
	}

	fmt.Println(string(request.Body))

	if !request.Ok {
		return fmt.Errorf("could not create account, Status Code: %v, Body: %v", request.StatusCode, string(request.Body))
	}

	if !strings.Contains(string(request.Body), `"bSuccess":true`) {
		return nil
	}

	return fmt.Errorf("could not create account, Status Code: %v, Body: %v", request.StatusCode, string(request.Body))
}

func (in *Instance) GenerateAccount() error {
	if err := in.SendVerificationEmail(); err != nil {
		fmt.Println(err.Error() + "2")
		return err
	}

	link, err := hotmailbox.GetLink(120, in.Email+":"+in.EmailPassword, in.SessionID)

	if err != nil {
		fmt.Println(err.Error() + "1")
		return err
	}

	if err := in.VerifyEmail(link); err != nil {
		fmt.Println(err.Error() + "3")
		return err
	}

	if err := in.CreateAccount(); err != nil {
		fmt.Println(err.Error() + "4")
		return err
	}

	return nil
}
