package middleware

import (
	logger "Sellix/Core/Log"
	sellix "Sellix/Core/SellixAPI"
	types "Sellix/Core/Types"
	"strings"
	"sync"
	"time"
)

func (in *Client) CheckToken(token string, flags []Flag, nitro *types.Nitro, aged *types.Age) (bool, error) {
	isTokenUnlocked, err := in.WithLockCheck(token)

	if err != nil {
		return false, err
	}

	if !isTokenUnlocked {
		return false, nil
	}

	for _, checkFlag := range flags {
		valid, err := checkFlag(token)

		if err != nil {
			return false, err
		}

		if !valid {
			return false, nil
		}
	}

	if nitro.CheckForExpiry {
		valid, err := in.CheckNitroExpiry(token, nitro.NitroExpiryThreshold)

		if err != nil {
			return false, err
		}

		if !valid {
			return false, nil
		}
	}

	if aged.CheckForAge {
		MinimumAge := time.Unix(aged.MinimumAge*86000, 0)

		valid, err := in.CheckTokenAge(token, MinimumAge)

		if err != nil {
			return false, err
		}

		if !valid {
			return false, nil
		}
	}

	return true, nil
}

func (in *Instance) CreateCheckerHandler(product *sellix.ProductObj, flags *types.Flags) {
	var (
		Valid       []any
		SignedFlags []Flag
		Wg          *sync.WaitGroup = &sync.WaitGroup{}
	)

	for _, token := range product.Serials {
		fullToken := token

		if strings.Contains(token.(string), ":") {
			token = strings.Split(token.(string), ":")[2]
		}

		instance := in.NewTokenInstance(token.(string), types.Proxies.Next())

		if instance == nil {
			continue
		}

		if !IsToken(token.(string)) {
			continue
		}

		func() {
			if flags.Nitro.CheckForNitro {
				SignedFlags = append(SignedFlags, instance.WithNitroCheck)
			}

			if flags.Nitro.CheckForBoosts {
				SignedFlags = append(SignedFlags, instance.WithBoostsCheck)
			}

			if flags.IsEv {
				SignedFlags = append(SignedFlags, instance.WithEVCheck)
			}

			if flags.IsPV {
				SignedFlags = append(SignedFlags, instance.WithPVCheck)
			}

			if flags.IsFlagged {
				SignedFlags = append(SignedFlags, instance.WithFlagCheck)
			}
		}()

		Wg.Add(1)
		go func(token string) {
			defer Wg.Done()

			status, err := instance.CheckToken(token, SignedFlags, flags.Nitro, flags.Age)

			if err != nil {
				logger.LogError(logger.GetStackTrace(), "Could not check token, Error: %v", err)
				return
			}

			if status {
				Valid = append(Valid, fullToken)
			}
		}(token.(string))

	}

	Wg.Wait()

	changes, err := in.Sellix.EditProduct(Valid, product.Uniqid)

	if err != nil {
		logger.LogError(logger.GetStackTrace(), "Could not edit sellix product, Error: %v", err)
		return
	}

	logger.LogInfo(logger.GetStackTrace(), "Successfully editted product. Amount of products removed: %v.", changes)
}

func (in *Instance) CheckAllProducts(products *types.Products) {
	var (
		Wg    *sync.WaitGroup = &sync.WaitGroup{}
		Guard                 = make(chan struct{}, types.Cfg.MaxThreads)
	)

	for _, product := range *products {
		info, err := in.Sellix.GetProduct(product.UniqueID)

		if err != nil {
			logger.LogError(logger.GetStackTrace(), "Could not get sellix product, Error: %v", err)
			continue
		}

		Guard <- struct{}{}
		Wg.Add(1)
		go func(flags *types.Flags) {
			defer Wg.Done()

			in.CreateCheckerHandler(info, flags)
			<-Guard
		}(&product.Flags)
	}

	Wg.Wait()
}
