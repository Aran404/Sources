package middleware

import (
	"fmt"
	"strings"
	"time"

	types "github.com/Aran404/Token-Checker/Internal/Types"
)

func (in *Client) CheckToken(token string, flags, uFlags []Flag, nitro *types.Nitro, aged *types.Age) (r Reason, err error) {
	r.Dump = new(TokenDump)

	defer func() {
		r.Dump.Boosts, _ = in.GetBoostsCount(token)
		r.Dump.Info = in.InfoObj[token]
		r.Dump.DateCreated = GetUserCreatedDate(GetID(token))

		if val, ok := in.NitroObj[token]; ok {
			if len(*val) > 0 {
				r.Dump.NitroExpiry, _ = in.GetNitroExpiry(token)
			}
		}

		in.GetFriends()
		in.GetDms()
		in.GetGuilds()

		r.Dump.DMs = len(in.DMs)
		r.Dump.Guilds = len(in.Guilds)
		r.Dump.Friends = len(in.Friends)
	}()

	locked, err := in.WithLockCheck(token)

	if err != nil {
		return r, err
	}

	if locked {
		r.Reason = in.Reason
		return r, nil
	}

	invalid, err := in.WithInvalidCheck(token)

	if err != nil {
		return r, err
	}

	if invalid {
		r.Reason = in.Reason
		return r, nil
	}

	for _, checkFlag := range uFlags {
		_, err := checkFlag(token)

		if err != nil {
			continue
		}
	}

	for _, checkFlag := range flags {
		valid, err := checkFlag(token)

		if err != nil {
			return r, err
		}

		if !valid {
			r.Reason = in.Reason
		}
	}

	if r.Reason != "" {
		return r, nil
	}

	if nitro.CheckForExpiry {
		valid, err := in.CheckNitroExpiry(token, nitro.NitroExpiryThreshold)

		if err != nil {
			return r, err
		}

		if !valid {
			r.Reason = in.Reason
			return r, nil
		}
	}

	if aged.CheckForAge {
		MinimumAge := time.Now().Add(time.Second * time.Duration(-aged.MinimumAge))

		valid, err := in.CheckTokenAge(token, MinimumAge)

		if err != nil {
			return r, err
		}

		if !valid {
			r.Reason = in.Reason
			return r, nil
		}
	}

	r.Valid = true

	return r, nil
}

func (in *Instance) CreateCheckerHandler(token interface{}, flags *types.Flags, proxy string) (*Reason, error) {
	var (
		SignedFlags   []Flag
		UnsignedFlags []Flag
	)

	if strings.Contains(token.(string), ":") {
		token = strings.Split(token.(string), ":")[2]
	}

	instance, err := in.NewTokenInstance(token.(string), proxy)

	if err != nil {
		return nil, fmt.Errorf("could not create instance, error: %v", err)
	}

	defer func() {
		instance.Client.CloseIdleConnections()
		instance = nil
	}()

	if !IsToken(token.(string)) {
		return nil, fmt.Errorf("input is not a token -> %v", token.(string))
	}

	func() {
		if flags.Nitro.CheckForNitro {
			SignedFlags = append(SignedFlags, instance.WithNitroCheck)
		} else {
			UnsignedFlags = append(UnsignedFlags, instance.WithNitroCheck)
		}

		if flags.Nitro.CheckForBoosts {
			SignedFlags = append(SignedFlags, instance.WithBoostsCheck)
		} else {
			UnsignedFlags = append(UnsignedFlags, instance.WithBoostsCheck)
		}

		if flags.IsEv {
			SignedFlags = append(SignedFlags, instance.WithEVCheck)
		} else {
			UnsignedFlags = append(UnsignedFlags, instance.WithEVCheck)
		}

		if flags.IsPV {
			SignedFlags = append(SignedFlags, instance.WithPVCheck)
		} else {
			UnsignedFlags = append(UnsignedFlags, instance.WithPVCheck)
		}

		if flags.IsFlagged {
			SignedFlags = append(SignedFlags, instance.WithFlagCheck)
		} else {
			UnsignedFlags = append(UnsignedFlags, instance.WithFlagCheck)
		}

		if flags.IsSubbed != nil {
			if *flags.IsSubbed {
				SignedFlags = append(SignedFlags, instance.WithSubCheck)
			} else {
				SignedFlags = append(SignedFlags, instance.WithNotSubCheck)
			}
		} else {
			UnsignedFlags = append(UnsignedFlags, instance.WithSubCheck)
			UnsignedFlags = append(UnsignedFlags, instance.WithNotSubCheck)
		}
	}()

	status, err := instance.CheckToken(token.(string), SignedFlags, UnsignedFlags, flags.Nitro, flags.Age)

	if err != nil {
		return nil, fmt.Errorf("could not check token, error: %v", err)
	}

	return &status, nil
}
