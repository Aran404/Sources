package main

import (
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	auth "github.com/Aran404/Token-Checker/Auth"
	config "github.com/Aran404/Token-Checker/Config"
	c "github.com/Aran404/Token-Checker/Internal/Main"
	log "github.com/Aran404/Token-Checker/Logger"
	settings "github.com/Aran404/Token-Checker/Settings"
	utils "github.com/Aran404/Token-Checker/Utils"
)

var (
	Config  config.Config
	Proxies *utils.Iterator
	Wg      *sync.WaitGroup = &sync.WaitGroup{}

	BoostAmount int32
	Success     int32
	JoinCount   int32
	BoostCount  int32

	Name string
	Bio  string
)

func init() {
	utils.Clear()
	utils.SetTitle("Boost Tool | Boostio")

	c.SetBuildNumber()
	config.LoadJson("Data/Config.json", &Config)

	auth.Api(settings.AppName, settings.OwnerID, settings.Version)
	auth.Init()
	auth.License(Config.License)

	go func() {
		for {
			auth.Api(settings.AppName, settings.OwnerID, settings.Version)
			auth.Init()
			auth.License(Config.License)

			time.Sleep(time.Hour)
		}
	}()

	if settings.USE_DEFAULT_WATERMARK_SETTINGS {
		Name = settings.Username
		Bio = settings.Bio
	} else {
		Name = Config.Watermark.Name
		Bio = Config.Watermark.Bio
	}

	if Config.UseProxies {
		Proxies = utils.NewFromFile("Data/proxies.txt")
	}
}

func createThread(token, invite, proxy string) {
	in, err := c.NewTokenInstance(token, proxy, Config.Captcha.Service, Config.Captcha.APIKey)

	if err != nil {
		log.LogError("On Create Instance, Error: %v", err)
		return
	}

	if err := in.Join(invite); err != nil {
		log.LogError("On Join, Token: %v, Error: %v", token, err)
		return
	}

	atomic.AddInt32(&JoinCount, 1)
	log.LogJoin("Successfully Joined discord.gg/%v. [%v/%v]", in.Invite, JoinCount, BoostAmount/2)

	if err := in.Boost(); err != nil {
		if err.Error() == "Not enough boosts on token." {
			utils.DeleteLine("Data/tokens.txt", token)
		}

		log.LogError("On Boost, Error: %v", err)
		return
	}

	atomic.AddInt32(&BoostCount, 2)
	log.LogSuccess("Successfully Boosted discord.gg/%v. [%v/%v]", in.Invite, BoostCount, BoostAmount)
	utils.DeleteLine("Data/tokens.txt", token)

	if err := in.Watermark(Name, Bio, ""); err != nil {
		log.LogError("On Watermark, Error: %v", err)
		return
	}
}

func main() {
	for {
		BoostAmount = 0
		Success = 0
		JoinCount = 0
		BoostCount = 0

		utils.Clear()

		Invite := log.LogInput("Server To Boost")
		Amount := log.LogInput("Amount (Max: %v)", len(utils.Readlines("Data/tokens.txt"))*2)

		AmountN, err := strconv.Atoi(Amount)

		if err != nil {
			log.LogPanic(err.Error())
		}

		utils.Clear()

		if AmountN%2 != 0 {
			log.LogRetryError("Amount must be even. Amount Requested: %v", Amount)
			continue
		}

		if AmountN > len(utils.Readlines("Data/tokens.txt"))*2 {
			log.LogRetryError("Amount must not be higher than amount of boosts available. Amount Requested: %v, Boosts Available: %v", Amount, len(utils.Readlines("Data/tokens.txt"))*2)
			continue
		}

		Tokens := utils.Readlines("Data/tokens.txt")
		BoostAmount = int32(AmountN)

		Start := time.Now()

		for i := 0; i < AmountN/2; i++ {
			Wg.Add(1)
			go func(i int) {
				defer Wg.Done()

				var Proxy string

				if Config.UseProxies && len(Proxies.Data) >= 1 {
					Proxy = Proxies.Next()
				}

				createThread(Tokens[i], Invite, Proxy)
			}(i)
		}

		Wg.Wait()

		log.LogInfo("Success! Boosted: [%v/%v]. Time Taken: %vs. Tokens Left: %v.", BoostCount, AmountN, time.Since(Start).Seconds(), len(utils.Readlines("Data/tokens.txt")))
		log.LogInput("Press Enter To Restart")
	}
}
