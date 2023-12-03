package types

type Config struct {
	License        string `json:"license"`
	Proxyless      bool   `json:"proxyless"`
	CustomPassword string `json:"customPassword"`
	Threads        int    `json:"threads"`
	ApiKey         string `json:"apiKey"`
}
