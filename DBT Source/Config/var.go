package config

type Config struct {
	License    string `json:"License"`
	UseProxies bool   `json:"UseProxies"`
	Watermark  struct {
		Name string `json:"Name"`
		Bio  string `json:"Bio"`
	} `json:"Watermark"`
	Captcha struct {
		APIKey  string `json:"ApiKey"`
		Service string `json:"Service"`
	} `json:"Captcha"`
}
