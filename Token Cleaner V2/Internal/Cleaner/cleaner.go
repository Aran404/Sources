package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	build "github.com/Aran404/Discord-Build-Number"
	config "github.com/Aran404/Token-Checker/Config"
)

var (
	BuildNumber   string
	SuperProperty string
)

func HandleRateLimit(body []byte) {
	var Response map[string]float64

	json.NewDecoder(bytes.NewBuffer(body)).Decode(&Response)

	timeout := Response["retry_after"] * float64(time.Second)

	time.Sleep(time.Duration(timeout))
}

func SetBuildNumber() error {
	if BuildNumber == "" {
		builder, err := build.New("")

		if err != nil {
			return err
		}

		BuildNumber, err = builder.GetBuildNumber()

		if err != nil {
			return err
		}

		SuperProperty = builder.GetSuperProperties()
	}

	return nil
}

func (in *Instance) DeleteServer(id string) error {
	url := "https://discord.com/api/v9/guilds/" + id + "/delete"

	response := in.AuthedRequest("POST", url, nil)

	if response.Error != nil {
		return response.Error
	}

	if !response.Ok {
		if response.StatusCode == http.StatusTooManyRequests {
			HandleRateLimit(response.Body)
			return in.DeleteServer(id)
		}

		return fmt.Errorf(ErrorOnClean, url, string(response.Body))
	}

	return nil
}

func (in *Instance) MapSettings(settings *config.Settings) {
	if settings.RemovePM {
		for _, id := range in.PaymentIDs {
			in.Requests = append(in.Requests, &Request{
				Endpoint: "https://discord.com/api/v9/users/@me/billing/payment-sources/" + id,
				Method:   "DELETE",
				Body:     nil,
				Callback: nil,
			})
		}
	}

	if settings.RemoveGuilds {
		for _, id := range in.Guilds {
			in.Requests = append(in.Requests, &Request{
				Endpoint: "https://discord.com/api/v9/users/@me/guilds/" + id,
				Method:   "DELETE",
				Body:     nil,
				Callback: func() error {
					return in.DeleteServer(id)
				},
			})
		}
	}

	if settings.RemoveFriends {
		for _, id := range in.Friends {
			in.Requests = append(in.Requests, &Request{
				Endpoint: "https://discord.com/api/v9/users/@me/relationships/" + id,
				Method:   "DELETE",
				Body:     nil,
			})
		}
	}

	if settings.RemoveDms {
		for _, id := range in.DMs {
			in.Requests = append(in.Requests, &Request{
				Endpoint: "https://discord.com/api/v9/channels/" + id + "?silent=false",
				Method:   "DELETE",
				Body:     nil,
			})
		}
	}

	if settings.RemoveAuths {
		for _, id := range in.AuthorizedApps {
			in.Requests = append(in.Requests, &Request{
				Endpoint: "https://discord.com/api/v9/oauth2/tokens/" + id,
				Method:   "DELETE",
				Body:     nil,
			})
		}
	}

	if settings.RemoveConnections {
		for _, url := range in.Connections {
			in.Requests = append(in.Requests, &Request{
				Endpoint: url,
				Method:   "DELETE",
				Body:     nil,
			})
		}
	}

	if settings.RemovePfp {
		in.Requests = append(in.Requests, &Request{
			Endpoint: "https://discord.com/api/v9/users/@me",
			Method:   "PATCH",
			Body:     strings.NewReader(`{"avatar":null}`),
		})
	}

	if settings.RemoveBio {
		in.Requests = append(in.Requests, &Request{
			Endpoint: "https://discord.com/api/v9/users/@me/profile",
			Method:   "PATCH",
			Body:     strings.NewReader(`{"bio":""}`),
		})
	}

	if settings.RemovePronouns {
		in.Requests = append(in.Requests, &Request{
			Endpoint: "https://discord.com/api/v9/users/@me/profile",
			Method:   "PATCH",
			Body:     strings.NewReader(`{"pronouns":""}`),
		})
	}

	if settings.RemoveStatus {
		in.Requests = append(in.Requests, &Request{
			Endpoint: "https://discord.com/api/v9/users/@me/settings-proto/1",
			Method:   "PATCH",
			Body:     strings.NewReader(`{"settings":"Wg4KCAoGb25saW5lGgIIAQ=="}`),
		})
	}

	if settings.RemoveHypesquad {
		in.Requests = append(in.Requests, &Request{
			Endpoint: "https://discord.com/api/v9/hypesquad/online",
			Method:   "DELETE",
			Body:     nil,
		})
	}
}

func (in *Instance) CarryRequests() error {
	for _, req := range in.Requests {
	retry:
		response := in.AuthedRequest(req.Method, req.Endpoint, req.Body)

		if response.Error != nil {
			return response.Error
		}

		if !response.Ok {
			if response.StatusCode == http.StatusTooManyRequests {
				HandleRateLimit(response.Body)
				goto retry
			}

			if req.Callback != nil {
				if err := req.Callback(); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

func (in *Instance) Clean(settings *config.Settings) error {
	if errs := in.ScraperTasks(); len(errs) > 0 {
		message := fmt.Errorf("could not clean, Errors: %v", errs)
		return message
	}

	in.MapSettings(settings)

	if err := in.CarryRequests(); err != nil {
		return err
	}

	return nil
}
