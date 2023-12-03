package Captcha

import (
	capsolver_go "github.com/capsolver/capsolver-go"
)

func Captcha(apikey, host, auth, webkey, rqdata string) (string, error) {
	capSolver := capsolver_go.CapSolver{ApiKey: apikey}
	s, err := capSolver.Solve(
		map[string]any{
			"type":        "HCaptchaTurboTask",
			"websiteURL":  "https://discord.com/",
			"websiteKey":  webkey,
			"isInvisible": false,
			"enterprisePayload": map[string]any{
				"rqdata": rqdata,
			},
			"proxy":     "http:" + host + ":" + auth,
			"userAgent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/117.0.0.0 Safari/537.36",
		})

	if err != nil {
		return "", err
	}

	return s.Solution.GRecaptchaResponse, nil
}
