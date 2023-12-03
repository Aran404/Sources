package config

import (
	"encoding/json"
	"os"
	"time"

	logger "github.com/Aran404/Token-Checker/Logger"
)

var config *Config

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

func InitConfig() *Config {
	LoadJson("Data/Config.json", &config)
	go WaitForChanges(config, "Data/Config.json")

	return config
}
