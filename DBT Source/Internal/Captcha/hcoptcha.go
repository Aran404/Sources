package Captcha

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"
)

func Hcoptcha(apikey, host, auth, webkey, rqdata string) (string, error) {
	client := http.Client{Timeout: 30 * time.Second}
	proxy := auth + "@" + host

	payload := map[string]interface{}{
		"task_type": "hcaptchaEnterprise",
		"api_key":   apikey,
		"data": map[string]string{
			"sitekey": webkey,
			"url":     "https://discord.com",
			"proxy":   proxy,
			"rqdata":  rqdata,
		},
	}
	jsonPayload, err := json.Marshal(payload)

	if err != nil {
		return "", err
	}

	req1, _ := http.NewRequest("POST", "https://api.hcoptcha.online/api/createTask", bytes.NewBuffer(jsonPayload))
	req1.Header.Set("Content-Type", "application/json")

	resp1, err := client.Do(req1)
	if err != nil {
		return "", err
	}
	bodytext1, _ := io.ReadAll(resp1.Body)

	defer resp1.Body.Close()
	var hcopresp hcopResponse
	if err != nil {
		return "", err
	}

	err = json.Unmarshal(bodytext1, &hcopresp)

	if err != nil {
		return "", err
	}

	if hcopresp.TaskID != "" {
		for i := 0; i < 10; i++ {
			json2 := hcoptPay{
				APIKey: apikey,
				TaskID: hcopresp.TaskID,
			}
			p2, _ := json.Marshal(json2)

			req2, _ := http.NewRequest("POST", "https://api.hcoptcha.online/api/getTaskData", bytes.NewReader(p2))
			req2.Header.Set("Content-Type", "application/json")

			resp2, err := client.Do(req2)
			if err != nil {
				return "", err
			}

			defer resp2.Body.Close()
			var hcoptresp hcopSol
			bodytext2, _ := io.ReadAll(resp2.Body)

			err = json.Unmarshal(bodytext2, &hcoptresp)
			if err != nil {
				return "", err
			}

			if hcoptresp.Task.State != "completed" && hcoptresp.Task.State != "processing" {
				return "", errors.New(hcoptresp.Task.State)
			} else if hcoptresp.Task.State == "completed" {
				return hcoptresp.Task.CaptchaKey, nil
			} else {
				time.Sleep(time.Second * 2)
				continue
			}
		}
	} else {
		return "", errors.New(string(bodytext1))
	}

	return "", nil
}
