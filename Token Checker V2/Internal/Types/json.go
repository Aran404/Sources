package types

type Flags struct {
	Nitro     *Nitro
	Age       *Age
	IsSubbed  *bool
	IsEv      bool
	IsPV      bool
	IsFlagged bool
}

type StatsList struct {
	Nitro              []string
	NitroExpiry        []string
	TwoBoostsAvailable []string
	Age                []string
	EV                 []string
	PV                 []string
	Invalid            []string
	Locked             []string
	Subbed             []string
	NonSubbed          []string
	Flagged            []string
}

type Stats struct {
	Nitro              chan string
	NitroExpiry        chan string
	TwoBoostsAvailable chan string
	Age                chan string
	EV                 chan string
	PV                 chan string
	Invalid            chan string
	Locked             chan string
	Subbed             chan string
	NonSubbed          chan string
	Flagged            chan string
}

type Nitro struct {
	CheckForNitro        bool
	CheckForBoosts       bool
	CheckForExpiry       bool
	NitroExpiryThreshold uint
}

type Age struct {
	CheckForAge bool
	MinimumAge  int64
}
