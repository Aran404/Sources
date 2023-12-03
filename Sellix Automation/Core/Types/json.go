package types

type Products []struct {
	UniqueID string `json:"UniqueID"`
	Flags    Flags  `json:"Flags"`
}

type Flags struct {
	Nitro     *Nitro `json:"Nitro"`
	Age       *Age   `json:"Age"`
	IsEv      bool   `json:"IsEv"`
	IsPV      bool   `json:"IsPV"`
	IsFV      bool   `json:"IsFV"`
	IsFlagged bool   `json:"IsFlagged"`
}

type Nitro struct {
	CheckForNitro        bool `json:"CheckForNitro"`
	CheckForBoosts       bool `json:"CheckForBoosts"`
	CheckForExpiry       bool `json:"CheckForExpiry"`
	NitroExpiryThreshold uint `json:"NitroExpiryThreshold"`
}

type Age struct {
	CheckForAge bool  `json:"CheckForAge"`
	MinimumAge  int64 `json:"Time"`
}
