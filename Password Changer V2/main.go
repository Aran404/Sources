package main

import (
	core "Telegram/Core/Changer"
	log "Telegram/Core/Log"
	types "Telegram/Core/Types"
	utils "Telegram/Core/Utils"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gookit/color"
)

var (
	BuildNumber string
	Success     int64
	Config      types.Config
	Tokens      []string
	Proxies     *utils.Iterator
	Mutex       *sync.Mutex     = &sync.Mutex{}
	Wg          *sync.WaitGroup = &sync.WaitGroup{}
	CheckAuth   bool            = false
	Name        string          = "Password Changer"
	Ownerid     string          = "bm86IRVoJA"
	Version     string          = "1.0"
)

func init() {
	utils.Clear()

	types.LoadJson("Data/Config.json", &Config)

	// auth.Api(Name, Ownerid, Version)
	// auth.Init()
	// auth.License(Config.License)

	if !Config.Proxyless {
		Proxies = utils.NewFromFile("Data/proxies.txt")
	}

	Tokens = utils.Readlines("Data/tokens.txt")
}

func createThread(proxy, folder, token string) {
	defer func() {
		if r := recover(); r != nil {
			log.LogError(log.GetStackTrace(), "Goroutine Panicked, Error: %v", r)
		}
	}()

	in, err := core.New(Config.ApiKey, token, proxy)

	if err != nil {
		log.LogError(log.GetStackTrace(), err.Error())
		return
	}

	tokenStatus, err := in.CheckToken()

	if err != nil {
		log.LogError(log.GetStackTrace(), err.Error())
		return
	}

	switch tokenStatus {
	case 401:
		log.LogError(log.GetStackTrace(), "Invalid Token >> %v", token)
		utils.DeleteLine("Data/tokens.txt", token)
		return

	case 429:
		log.LogError(log.GetStackTrace(), "Ratelimited Token >> %v", in.Token)
		return

	case 403:
		log.LogError(log.GetStackTrace(), "Locked Token >> %v", token)
		utils.DeleteLine("Data/tokens.txt", token)
		return
	case 200, 201, 204:
	default:
		log.LogError(log.GetStackTrace(), "Unknown Status Code, Code: %v", tokenStatus)
		return
	}

	in.BuildNumber = "239468"

	in.SetPassword(Config.CustomPassword)

	err = in.SetSuperProperty()

	if err != nil {
		log.LogError(log.GetStackTrace(), err.Error())
		return
	}

	NewToken, err := in.ChangePassword()

	if err != nil {
		if err == core.ErrorInvalidPassword {
			utils.DeleteLine("Data/tokens.txt", token)
			log.LogError(log.GetStackTrace(), "Could not change password, Error: %v, Token: %v", err, in.Token)
			return
		}

		log.LogError(log.GetStackTrace(), err.Error())

		return
	}

	utils.AppendLine(folder+"/changed_tokens.txt", fmt.Sprintf("%v:%v:%v", strings.Split(token, ":")[0], in.NewPassword, NewToken), Mutex)
	utils.DeleteLine("Data/tokens.txt", token)
	log.LogInfo(log.GetStackTrace(), "Successfully Changed Token: %v | %v -> %v", strings.Split(in.Token, ".")[0]+".*****", in.OldPassword, in.NewPassword)

	atomic.AddInt64(&Success, 1)
}

func main() {
	start := time.Now()

	color.Print(
		`<fg=blue>
██╗     ██╗████████╗███████╗    ███████╗██╗   ██╗██████╗ ██████╗ ██╗     ██╗███████╗███████╗
██║     ██║╚══██╔══╝██╔════╝    ██╔════╝██║   ██║██╔══██╗██╔══██╗██║     ██║██╔════╝██╔════╝
██║     ██║   ██║   █████╗      ███████╗██║   ██║██████╔╝██████╔╝██║     ██║█████╗  ███████╗
██║     ██║   ██║   ██╔══╝      ╚════██║██║   ██║██╔═══╝ ██╔═══╝ ██║     ██║██╔══╝  ╚════██║
███████╗██║   ██║   ███████╗    ███████║╚██████╔╝██║     ██║     ███████╗██║███████╗███████║
╚══════╝╚═╝   ╚═╝   ╚══════╝    ╚══════╝ ╚═════╝ ╚═╝     ╚═╝     ╚══════╝╚═╝╚══════╝╚══════╝
</><fg=white></>
`,
	)

	utils.SetTitle("Lite Supplies")

	folder := time.Now().Format("2006-01-02 15-04-05")

	os.Mkdir("Output/"+folder, os.ModePerm)
	os.Create("Output/" + folder + "/changed_tokens.txt")

	guard := make(chan struct{}, Config.Threads)

	for _, v := range Tokens {
		var Proxy string

		if !Config.Proxyless {
			Proxy = Proxies.Next()
		}

		Wg.Add(1)
		guard <- struct{}{}
		go func(token string) {
			defer Wg.Done()

			createThread(Proxy, "Output/"+folder, token)
			<-guard
		}(v)
	}

	Wg.Wait()

	log.LogInfo(log.GetStackTrace(), "Successfully changed %v/%v passwords in %v second(s)", Success, len(Tokens), time.Since(start).Seconds())
	log.LogInput("Press Enter To Exit")
}
