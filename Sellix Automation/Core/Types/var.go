package types

import utils "Sellix/Core/Utils"

var (
	Cfg         *Config   = new(Config)
	AllProducts *Products = new(Products)
	Proxies     *utils.Iterator
)

func Init() {
	LoadJson("Data/config.json", Cfg)
	WaitForChanges(Cfg, "Data/config.json")

	LoadJson("Data/products.json", AllProducts)
	WaitForChanges(AllProducts, "Data/products.json")

	Proxies = utils.NewFromFile("Data/proxies.txt")
}
