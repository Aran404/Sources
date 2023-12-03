package changer

import (
	client "Telegram/Core/Client"
	utils "Telegram/Core/Utils"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	build "github.com/Aran404/Discord-Build-Number"
)

func New(apiKey, fullToken, proxy string) (*Instance, error) {
	c := client.NewOptions()
	c.SetNewCookieJar()
	c.SetTimeout(90)

	httpClient, err := c.NewClient()

	if err != nil {
		return nil, err
	}

	if proxy != "" {
		c.SetProxy("https://" + proxy)
	}

	// if strings.Contains(proxy, "@") {
	// 	subs := strings.Split(proxy, "@")
	// 	proxy = fmt.Sprintf("%v:%v", subs[1], subs[0])
	// }

	client := &client.Client{HttpClient: *httpClient}

	return &Instance{
		Client:      client,
		Token:       strings.Split(fullToken, ":")[2],
		OldPassword: strings.Split(fullToken, ":")[1],
		ApiKey:      apiKey,
		Proxy:       proxy,
	}, nil
}

func (in *Instance) SetBuildNum(b ...string) error {
	if len(b) == 0 {
		builder, err := build.New(in.Proxy)

		if err != nil {
			return err
		}

		buildNum, err := builder.GetBuildNumber()
		fmt.Println(buildNum, err)

		if err != nil {
			return err
		}

		in.BuildNumber = buildNum
		in.Client = (*client.Client)(builder.Client)
	}

	in.BuildNumber = b[0]

	fmt.Println(in.BuildNumber)
	return nil
}

func (in *Instance) SetSuperProperty() error {
	if in.Proxy != "" {
		in.Client.SetProxy("http://" + in.Proxy)
	}

	if in.BuildNumber == "" {
		return errors.New("build number not initialized")
	}

	parsed := `{"os":"Windows","browser":"Discord Client","release_channel":"stable","client_version":"1.0.9020","os_version":"10.0.19045","os_arch":"x64","app_arch":"ia32","system_locale":"en-US","browser_user_agent":"Mozilla/5.0 (Windows NT 10.0; WOW64) AppleWebKit/537.36 (KHTML, like Gecko) discord/1.0.9020 Chrome/108.0.0.0 Electron/22.3.26 Safari/537.36","browser_version":"22.3.26","client_build_number":%s,"native_build_number":38517,"client_event_source":null,"design_id":0}`
	in.SuperProperty = base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf(parsed, in.BuildNumber)))

	return nil
}

func (in *Instance) SetPassword(password ...string) {
	if len(password) <= 0 {
		in.NewPassword = utils.RandStr(8)
		return
	}

	var NewPassword strings.Builder = strings.Builder{}

	for _, v := range password[0] {
		if string(v) == "*" {
			NewPassword.WriteString(utils.RandStr(1))
		} else {
			NewPassword.WriteRune(v)
		}
	}

	in.NewPassword = NewPassword.String()
}

func (in *Instance) CheckToken() (int, error) {
	resp := client.Request("GET", "https://discord.com/api/v9/users/@me", nil, map[string]string{
		"authorization": in.Token,
	}, true, in.Client)

	if resp.Error != nil {
		return -1, resp.Error
	}

	return resp.StatusCode, nil
}
