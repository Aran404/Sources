package types

import (
	"encoding/json"
	"os"
	"time"

	logger "Telegram/Core/Log"
)

func WaitForChanges(c *Config, path string) {
	for {
		LoadJsonUnsafe(path, c)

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

// Errors are ignored
func LoadJsonUnsafe(file string, c any) {
	jsonFile, _ := os.Open(file)

	defer jsonFile.Close()

	json.NewDecoder(jsonFile).Decode(&c)
}
