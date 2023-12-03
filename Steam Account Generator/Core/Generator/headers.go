package generator

var (
	CommonPayloadHeaders = map[string]string{}

	JoinHeaders = map[string]string{
		"Accept":                    "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7",
		"Accept-Encoding":           "*/*",
		"Accept-Language":           "en-US,en;q=0.9",
		"Connection":                "keep-alive",
		"Host":                      "store.steampowered.com",
		"Purpose":                   "prefetch",
		"Referer":                   "https://www.google.com/",
		"Sec-Fetch-Dest":            "empty",
		"Sec-Fetch-Mode":            "no-cors",
		"Sec-Fetch-Site":            "none",
		"Sec-Purpose":               "prefetch;anonymous-client-ip",
		"Upgrade-Insecure-Requests": "1",
		"User-Agent":                "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36",
	}

	RefreshHeader = map[string]string{
		"Accept":              "text/javascript, text/html, application/xml, text/xml, */*",
		"Accept-Encoding":     "*/*",
		"Accept-Language":     "en-US,en;q=0.9",
		"Connection":          "keep-alive",
		"Content-Type":        "application/x-www-form-urlencoded; charset=UTF-8",
		"Origin":              "https://store.steampowered.com",
		"Referer":             "https://store.steampowered.com/join/?gclid=Cj0KCQjwm66pBhDQARIsALIR2zAtSsNorSzp0VSGROYerlE_inKLw13U8re0hHJ5fBCE7pLfsHAir10aAkshEALw_wcB",
		"sec-ch-ua":           "\"Chromium\";v=\"112\", \"Not)A;Brand\";v=\"24\", \"Google Chrome\";v=\"112\"",
		"sec-ch-ua-mobile":    "?1",
		"sec-ch-ua-platform":  "\"Android\"",
		"Sec-Fetch-Dest":      "empty",
		"Sec-Fetch-Mode":      "cors",
		"Sec-Fetch-Site":      "same-origin",
		"User-Agent":          "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/112.0.0.0 Mobile Safari/537.36",
		"X-Prototype-Version": "1.7",
		"X-Requested-With":    "XMLHttpRequest",
	}

	SubmitHeaders = map[string]string{
		"Accept":             "*/*",
		"Accept-Encoding":    "*/*",
		"Accept-Language":    "en-US,en;q=0.9",
		"Connection":         "keep-alive",
		"Content-Type":       "application/x-www-form-urlencoded; charset=UTF-8",
		"Host":               "store.steampowered.com",
		"Origin":             "https://store.steampowered.com",
		"Referer":            "https://store.steampowered.com/join/?gclid=Cj0KCQjwm66pBhDQARIsALIR2zAtSsNorSzp0VSGROYerlE_inKLw13U8re0hHJ5fBCE7pLfsHAir10aAkshEALw_wcB",
		"sec-ch-ua":          "\"Chromium\";v=\"112\", \"Not)A;Brand\";v=\"24\", \"Google Chrome\";v=\"112\"",
		"sec-ch-ua-mobile":   "?1",
		"sec-ch-ua-platform": "\"Android\"",
		"Sec-Fetch-Dest":     "empty",
		"Sec-Fetch-Mode":     "cors",
		"Sec-Fetch-Site":     "same-origin",
		"User-Agent":         "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/112.0.0.0 Mobile Safari/537.36",
		"X-Requested-With":   "XMLHttpRequest",
	}
)
