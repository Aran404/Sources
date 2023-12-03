package config

type Config struct {
	UseProxies bool `json:"UseProxies"`
	MaxThreads int  `json:"MaxThreads"`
}

type Settings struct {
	RemoveGuilds      bool `json:"remove_guilds"`
	RemoveFriends     bool `json:"remove_friends"`
	RemoveDms         bool `json:"remove_dms"`
	RemovePfp         bool `json:"remove_pfp"`
	RemoveBio         bool `json:"remove_bio"`
	RemoveBanner      bool `json:"remove_banner"`
	RemoveStatus      bool `json:"remove_status"`
	RemoveAuths       bool `json:"remove_auths"`
	RemoveConnections bool `json:"remove_connections"`
	RemovePronouns    bool `json:"remove_pronouns"`
	RemovePM          bool `json:"remove_pms"`
	RemoveHypesquad   bool `json:"remove_hypesquad"`
}
