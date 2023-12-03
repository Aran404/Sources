package main

import (
	generator "Telegram/Core/Generator"
	hotmailbox "Telegram/Core/Hotmailbox"
	logger "Telegram/Core/Log"
	types "Telegram/Core/Types"
	utils "Telegram/Core/Utils"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var (
	Proxies   *utils.Iterator
	Config    = &types.Config{}
	Mutex     = &sync.Mutex{}
	Wg        = &sync.WaitGroup{}
	Generated = []string{}
	Ticker    = time.NewTicker(time.Millisecond * 10)
)

func init() {
	utils.Clear()
	types.LoadJson("Data/Config.json", Config)
	go types.WaitForChanges(Config, "Data/Config.json")

	Proxies = utils.NewFromFile("Data/proxies.txt")

	utils.ShuffleArray(&Proxies.Data)
}

func GenerateAccount(success *int32) {
	var EmailPassword string

	instance, err := generator.NewGeneratorInstance(Config.Captcha.APIKey, Proxies.Next(), Config.Captcha.MaxRetries)

	if err != nil {
		logger.LogError(logger.GetStackTrace(), "Could not create a new generator instance, Error: %v", err.Error())
		return
	}

	instance.SetDisplayName(Config.Generator.DisplayName, Config.Generator.DisplayNameSuffix)
	instance.SetPassword(Config.Generator.CustomPassword, Config.Generator.PasswordSuffix)
	instance.Config = Config

	emailInstance := hotmailbox.NewClient(Config.Hotmailbox.APIKey)

	emails, err := emailInstance.GetNewEmails(1, strings.Contains(Config.Hotmailbox.Domain, "outlook"))

	if err != nil {
		logger.LogError(logger.GetStackTrace(), "Could not get email, Error: %v", err)
		return
	}

	combo := emails[0]

	EmailPassword = strings.Split(combo, ":")[1]

	instance.SetEmail(strings.Split(combo, ":")[0])
	instance.EmailPassword = EmailPassword

	err = instance.GenerateAccount()

	if err != nil {
		logger.LogError(logger.GetStackTrace(), "Could not generate a new account, Error: %v", err.Error())
		return
	}

	atomic.AddInt32(success, 1)

	utils.AppendLine("Output/generated_accounts.txt", fmt.Sprintf("%v:%v", instance.Email, instance.Password), Mutex)
	utils.AppendLine("Output/saved_accounts.txt", fmt.Sprintf("%v:%v|%v:%v", instance.Email, instance.Password, instance.Email, EmailPassword), Mutex)

	logger.LogInfo(logger.GetStackTrace(), "Successfully generated a Steam Account: [%v:%v]", instance.DisplayName, instance.Password)
	Generated = append(Generated, fmt.Sprintf("%v:%v", instance.Email, instance.Password))
}

func main() {
	successes := new(int32)
	started := time.Now()

	go func() {
		for {
			utils.SetTitle("Steam Creator | Created: %d/%d | Time Elapsed: %vs", *successes, Config.Threads.AmountOfAccounts, int(time.Since(started).Seconds()))
			<-Ticker.C
		}
	}()

	guard := make(chan struct{}, Config.Threads.MaxThreads)

	for i := 0; i < Config.Threads.AmountOfAccounts; i++ {
		Wg.Add(1)

		guard <- struct{}{}
		go func() {
			defer Wg.Done()

			GenerateAccount(successes)
			<-guard
		}()
	}

	Wg.Wait()

	logger.LogInfo(logger.GetStackTrace(), "Successfully generated %d/%d Steam Accounts. [%vs]", *successes, Config.Threads.AmountOfAccounts, int(time.Since(started).Seconds()))

}
