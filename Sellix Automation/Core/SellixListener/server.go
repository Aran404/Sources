package sellix

import (
	log "Sellix/Core/Log"
	middleware "Sellix/Core/Middleware"
	types "Sellix/Core/Types"
	"bytes"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

var Mutex = &sync.Mutex{}

func LogHTTPError(w http.ResponseWriter, err string, status int) {
	log.LogError(log.GetStackTrace(), err)

	http.Error(w, err, status)
}

func (in *Instance) IsAuthorized(signature string, payload []byte) bool {
	secret := []byte(in.WebhookSecret)

	hash := hmac.New(sha512.New, secret)

	hash.Write(payload)

	realSig := hex.EncodeToString(hash.Sum(nil))

	return realSig == signature
}

func (in *Instance) Listener(w http.ResponseWriter, r *http.Request) {
	var (
		timeStart                     = time.Now()
		wg                            = &sync.WaitGroup{}
		guard                         = make(chan struct{}, types.Cfg.MaxThreads)
		Valid       []string          = []string{}
		Invalid     []string          = []string{}
		SignedFlags []middleware.Flag = []middleware.Flag{}
	)

	payload, err := io.ReadAll(r.Body)

	if err != nil {
		LogHTTPError(w, fmt.Sprintf("Could not read payload, Error: %v", err), http.StatusBadRequest)
		return
	}

	if !in.IsAuthorized(r.Header.Get("x-sellix-signature"), payload) {
		LogHTTPError(w, "You do not have access to this resource.", http.StatusUnauthorized)
		return
	}

	if r.Header.Get("X-Sellix-Event") != "order:created" {
		LogHTTPError(w, "You do not have access to this resource.", http.StatusUnauthorized)
		return
	}

	var Payload *Order

	if err := json.NewDecoder(bytes.NewBuffer(payload)).Decode(&Payload); err != nil {
		LogHTTPError(w, fmt.Sprintf("Could not decode JSON payload. Error: %v", err), http.StatusInternalServerError)
		return
	}

	Flags := func() *types.Flags {
		for _, v := range *types.AllProducts {
			if v.UniqueID == Payload.Uniqid {
				return &v.Flags
			}
		}

		return nil
	}()

	for _, token := range Payload.Serials {
		guard <- struct{}{}
		wg.Add(1)

		go func(token string) {
			defer func() {
				wg.Done()
				<-guard
			}()

			fullToken := token

			if strings.Contains(token, ":") {
				token = strings.Split(token, ":")[2]
			}

			instance := in.NewTokenInstance(token, types.Proxies.Next())

			if instance == nil || !middleware.IsToken(token) {
				return
			}

			func() {
				if Flags.Nitro.CheckForNitro {
					SignedFlags = append(SignedFlags, instance.WithNitroCheck)
				}

				if Flags.Nitro.CheckForBoosts {
					SignedFlags = append(SignedFlags, instance.WithBoostsCheck)
				}

				if Flags.IsEv {
					SignedFlags = append(SignedFlags, instance.WithEVCheck)
				}

				if Flags.IsPV {
					SignedFlags = append(SignedFlags, instance.WithPVCheck)
				}

				if Flags.IsFlagged {
					SignedFlags = append(SignedFlags, instance.WithFlagCheck)
				}
			}()

			valid, err := instance.CheckToken(token, SignedFlags, Flags.Nitro, Flags.Age)

			if err != nil {
				log.LogError(log.GetStackTrace(), "Could not check token, Error: %v", err)
				return
			}

			if valid {
				Valid = append(Valid, fullToken)
			} else {
				Invalid = append(Invalid, fullToken)
			}
		}(token)
	}

	wg.Wait()

	message := fmt.Sprintf(SuccessMessagePublic, Payload.Product.Title, Payload.ProductID, Payload.Uniqid, time.Since(timeStart), time.Now().Format("2006/01/02"), len(Valid), len(Invalid))

	SendWebhook(message)

	w.WriteHeader(http.StatusNoContent)

}
