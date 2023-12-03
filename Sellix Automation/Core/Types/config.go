package types

import (
	"encoding/json"
	"os"
	"time"

	logger "Sellix/Core/Log"
)

type Config struct {
	DelayBetweenChecks int    `json:"DelayBetweenChecks"`
	MaxThreads         int    `json:"MaxThreads"`
	Webhook            string `json:"Webhook"`
	Sellix             struct {
		Bearer        string `json:"Bearer"`
		XMerchant     string `json:"XMerchant"`
		WebhookSecret string `json:"WebhookSecret"`
	} `json:"Sellix"`
}

func WaitForChanges(c any, path string) {
	for {
		LoadJson(path, c)

		time.Sleep(time.Millisecond * 100)
	}
}

func LoadJson(file string, c any) {
	jsonFile, err := os.Open(file)

	if err != nil {
		logger.LogPanic(logger.GetStackTrace(), "%v", err)
	}

	defer jsonFile.Close()

	err = json.NewDecoder(jsonFile).Decode(&c)

	if err != nil {
		logger.LogPanic(logger.GetStackTrace(), "%v", err)
	}
}
