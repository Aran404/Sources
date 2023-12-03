package config

type Config struct {
	UseProxies bool `json:"UseProxies"`
	MaxThreads int  `json:"MaxThreads"`
}

type Settings struct {
	CheckNitro              bool `json:"check_nitro"`
	CheckTwoBoostsAvailable bool `json:"check_two_boosts_available"`
	CheckPhoneVerified      bool `json:"check_phone_verified"`
	CheckEmailVerified      bool `json:"check_email_verified"`
	CheckSubbed             bool `json:"check_subbed"`
	CheckNonSubbed          bool `json:"check_non_subbed"`
	CheckFlagged            bool `json:"check_flagged"`
	CheckNitroThreshold     int  `json:"check_nitro_threshold,omitempty"`
	CheckAgeThreshold       int  `json:"check_age_threshold,omitempty"`
}
