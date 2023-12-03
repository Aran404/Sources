package main

import (
	"fmt"
	"os"
	"sync"
	"time"

	auth "github.com/Aran404/Token-Checker/Auth"
	checker "github.com/Aran404/Token-Checker/Internal/Checker"
	types "github.com/Aran404/Token-Checker/Internal/Types"
	log "github.com/Aran404/Token-Checker/Logger"
	utils "github.com/Aran404/Token-Checker/Utils"
)

var (
	ThreeMonths, OneMonths, Used, Invalid, Ratelimited, DPromos, NitroBoost, NitroBasic int

	Config types.Config
	Promos []string

	Mutex   = &sync.Mutex{}
	Proxies *utils.Iterator
	Wg      sync.WaitGroup
	Dated   = time.Now().Format("2006-01-02 15-04-05")

	name    = "Promo Checker"
	ownerid = "okG65CdT8i"
	version = "1.0"
)

func mask(s string) string {
	return s[:len(s)-5] + "****"
}

func init() {
	utils.Clear()

	types.LoadJson("Data/Config.json", &Config)

	auth.Api(name, ownerid, version)
	auth.Init()
	auth.License(Config.License)

	if err := os.Mkdir("Output/"+Dated, os.ModePerm); err != nil {
		log.LogPanic(err.Error())
	}

	Promos = utils.Readlines("Data/promos.txt")

	if Config.UseProxies {
		Proxies = utils.NewFromFile("Data/proxies.txt")
		utils.ShuffleArray(&Proxies.Data)
	}

	Promos = utils.RemoveDupes(Promos)
}

func createPromoThread(proxy, promo string) {
	in, err := checker.NewInstance(proxy)

	if err != nil {
		log.LogError("Could not create new instance, Error: %v", err)
		return
	}

	resp := in.Check(promo)

	response := resp.(*checker.Response)

	if response.Error != nil {
		log.LogError("Could not check promo Error: %v", response.Error)
		return
	}

	if response.IsInvalid {
		log.LogError("Invalid -> %v", promo)
		utils.DeleteLine("Data/promos.txt", promo)
		Invalid++
		return
	}

	if !response.IsValid {
		log.LogError("Used -> %v", mask(promo))
		utils.DeleteLine("Data/promos.txt", promo)
		utils.AppendLine("Output/"+Dated+"/used_promos.txt", promo, Mutex)
		Used++
		return
	}

	if !response.IsThreeMonth {
		log.LogInfo("One Month -> %v [%v Days]", mask(promo), response.Expiry)
		utils.DeleteLine("Data/promos.txt", promo)
		utils.AppendLine("Output/"+Dated+"/1_month_promos.txt", promo, Mutex)
		utils.AppendLine("Output/"+Dated+"/1_month_promos_dated.txt", fmt.Sprintf("Promo: %v | Expiry: %v Days", promo, response.Expiry), Mutex)
		OneMonths++
	} else {
		log.LogInfo("Three Months -> %v [%v Days]", mask(promo), response.Expiry)
		utils.DeleteLine("Data/promos.txt", promo)
		utils.AppendLine("Output/"+Dated+"/3_month_promos.txt", promo, Mutex)
		utils.AppendLine("Output/"+Dated+"/3_month_promos_dated.txt", fmt.Sprintf("Promo: %v | Expiry: %v Days", promo, response.Expiry), Mutex)
		ThreeMonths++
	}
}

func createGiftThread(proxy, gift string) {
	in, err := checker.NewInstance(proxy)

	if err != nil {
		log.LogError("Could not create new instance, Error: %v", err)
		return
	}

	resp := in.Check(gift, true)

	response := resp.(*checker.GiftResponse)

	if response.Error != nil {
		log.LogError("Could not check gift Error: %v", response.Error)
		return
	}

	if response.IsInvalid {
		log.LogError("Invalid -> %v", gift)
		utils.DeleteLine("Data/gifts.txt", gift)
		Invalid++
		return
	}

	if response.IsPromo {
		log.LogError("Is Promo -> %v", mask(gift))
		utils.DeleteLine("Data/gifts.txt", gift)
		utils.AppendLine("Output/"+Dated+"/promos.txt", gift, Mutex)
		DPromos++
		return
	}

	if response.IsUsed {
		log.LogError("Used -> %v", mask(gift))
		utils.DeleteLine("Data/gifts.txt", gift)
		utils.AppendLine("Output/"+Dated+"/used_gifts.txt", gift, Mutex)
		Used++
		return
	}

	if !response.IsBasic {
		log.LogInfo("Nitro Boost -> %v [%v Days]", mask(gift), response.Expiry)
		utils.DeleteLine("Data/gifts.txt", gift)
		utils.AppendLine("Output/"+Dated+"/nitro_boost.txt", gift, Mutex)
		utils.AppendLine("Output/"+Dated+"/nitro_boost_dated.txt", fmt.Sprintf("Gift: %v | Expiry: %v Days", gift, response.Expiry), Mutex)
		NitroBoost++
	} else {
		log.LogInfo("Nitro Basic -> %v [%v Days]", mask(gift), response.Expiry)
		utils.DeleteLine("Data/gifts.txt", gift)
		utils.AppendLine("Output/"+Dated+"/nitro_basic.txt", gift, Mutex)
		utils.AppendLine("Output/"+Dated+"/nitro_basic_dated.txt", fmt.Sprintf("Gift: %v | Expiry: %v Days", gift, response.Expiry), Mutex)
		NitroBasic++
	}
}

func main() {
	utils.Clear()

	module := log.LogInput("[1] Promo Checker\n[2] Gift Link Checker\n\n[>>]")

	if module != "1" && module != "2" {
		log.LogPanic("Module must be 1 Or 2, You Picked: %v", module)
	}

	utils.Clear()

	if module == "2" {
		Promos = utils.RemoveDupes(utils.Readlines("Data/gifts.txt"))
	}

	if module == "1" {
		go func() {
			for {
				utils.SetTitle("Boostio | 3 Months: %d | 1 Month: %d | Used: %d | Invalid: %d | Ratelimited: %d", ThreeMonths, OneMonths, Used, Invalid, Ratelimited)
				time.Sleep(time.Millisecond * 20)
			}
		}()
	} else {
		go func() {
			for {
				utils.SetTitle("Boostio | Nitro Boosts: %d | Nitro Basic: %d | Used: %d | Invalid: %d | Promos: %v | Ratelimited: %d", NitroBoost, NitroBasic, Used, Invalid, DPromos, Ratelimited)
				time.Sleep(time.Millisecond * 20)
			}
		}()
	}

	start := time.Now()

	guard := make(chan struct{}, Config.MaxThreads)

	for _, v := range Promos {
		if v == "" {
			continue
		}

		Wg.Add(1)

		var Proxy string

		if Config.UseProxies {
			Proxy = Proxies.Next()
		}

		guard <- struct{}{}
		go func(link string) {
			if module == "1" {
				createPromoThread(Proxy, link)
			} else {
				createGiftThread(Proxy, link)
			}

			Wg.Done()
			<-guard
		}(v)
	}

	Wg.Wait()

	end := time.Since(start).Seconds()

	fmt.Println()
	if module == "1" {
		log.LogSuccess("Checked %d promos(s) in %v seconds!", len(Promos), end)
		log.LogSuccess("3 Months: %d | 1 Months: %d | Used: %d | Invalid: %d | Ratelimited: %d", ThreeMonths, OneMonths, Used, Invalid, Ratelimited)
	} else {
		log.LogSuccess("Checked %d gift(s) in %v seconds!", len(Promos), end)
		log.LogSuccess("Nitro Boosts: %d | Nitro Basic: %d | Used: %d | Invalid: %d | Promos: %v | Ratelimited: %d", NitroBoost, NitroBasic, Used, Invalid, DPromos, Ratelimited)
	}
	fmt.Println()
	log.LogInput("Press Enter To Exit")
}
