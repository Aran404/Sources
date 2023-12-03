package generator

import (
	capsolver "Telegram/Core/Capsolver"
	utils "Telegram/Core/Utils"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/dchest/uniuri"
)

var (
	ParseHtmlString = func(b []byte, s string) string {
		return strings.Split(
			strings.Split(
				string(b), fmt.Sprintf(`name="%v" id="%v" value="`, s, s),
			)[1], `"`,
		)[0]
	}

	ParseJsonString = func(b []byte, s string) string {
		return strings.Split(
			strings.Split(
				string(b), fmt.Sprintf(`%v":"`, s),
			)[1], `"`,
		)[0]
	}

	WaitForEmailTicker = time.NewTicker(time.Second)

	ErrorEmailTimeout = errors.New("timed out while waiting for email verification flag")
)

func (in *Instance) SolveVisibleCaptcha(s_value string) (*capsolver.CaptchaResponse, error) {
	task := map[string]interface{}{
		"type":       "ReCaptchaV2EnterpriseTaskProxyLess",
		"websiteURL": "https://store.steampowered.com",
		"websiteKey": "6LdIFr0ZAAAAAO3vz0O0OQrtAefzdJcWQM2TMYQH",
		"userAgent":  "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/112.0.0.0 Mobile Safari/537.3",
		"enterprisePayload": map[string]string{
			"s": s_value,
		},
		"reload": strings.ReplaceAll(strings.Join(utils.Readlines("fetch.txt"), ""), " ", ""),
		"anchor": strings.ReplaceAll(strings.Join(utils.Readlines("anchor.txt"), ""), " ", ""),
	}

	solver := capsolver.NewSolver(in.CaptchaKey, in.CaptchaRetries)

	err := solver.CreateTask(task)

	if err != nil {
		return nil, err
	}

	result, err := solver.GetTaskResult()

	if err != nil {
		return nil, err
	}

	return result, nil
}

var RandomDomain = func() string {
	rand.Seed(time.Now().UnixNano())

	domains := [...]string{
		"@gmail.com",
		"@outlook.com",
		"@hotmail.com",
		"@yahoo.com",
	}

	domain := domains[rand.Intn(len(domains))]

	return domain
}

func GetDob() string {
	year := rand.Intn(20) + 1980
	month, day := rand.Intn(8)+1, rand.Intn(8)+1

	return fmt.Sprintf("%d-0%d-0%d", year, month, day)
}

func RandomEmail() string {
	domain := RandomDomain()
	prefix := uniuri.NewLen(8)

	return prefix + domain
}

func (in *Instance) CheckInstanceFields() {
	if in.DisplayName == "" {
		in.SetDisplayName()
	}

	if in.Email == "" {
		in.SetEmail()
	}

	if in.Password == "" {
		in.SetPassword()
	}
}

func RandomPassword(n int) string {
	return uniuri.NewLen(n)
}

func RandomSuffix(n int) string {
	return uniuri.NewLen(n)
}

func RandomStringSuffix(n int) string {
	return uniuri.NewLen(n)
}

func RandomDisplayName(n int) string {
	return uniuri.NewLen(n)
}
