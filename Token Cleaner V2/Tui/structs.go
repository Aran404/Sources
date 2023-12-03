package tui

import (
	"sync"
	"time"

	types "github.com/Aran404/Token-Checker/Internal/Types"
	utils "github.com/Aran404/Token-Checker/Utils"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
)

type Model struct {
	*tea.Program

	Quitting bool

	spinner spinner.Model

	mutex *sync.Mutex

	main    MainMenu
	config  *Config
	cleaner *Cleaner

	results []ResultMsg
}

type MainMenu struct {
	Chosen bool
	Choice int
}

type Cleaner struct {
	cleaned int64
	errors  int64
	tokens  []string
	start   time.Time
	config  *types.Config
	proxies *utils.Iterator
}

type ResultMsg struct {
	msg      string
	status   int
	duration time.Duration
}

type Config struct {
	Choices []struct {
		S        string
		Selected bool
	}
	Cursor int
}
