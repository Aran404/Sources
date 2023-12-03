package tui

import (
	"sync"

	config "github.com/Aran404/Token-Checker/Config"
	module "github.com/Aran404/Token-Checker/Internal/Cleaner"
	utils "github.com/Aran404/Token-Checker/Utils"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/muesli/reflow/indent"
)

const (
	StateMainMenu uint16 = iota
	StateConfigEditor
	StateCleaner
)

var (
	State      = StateMainMenu
	MainConfig *config.Config
)

func NewModel() Model {
	numRows := 10

	s := spinner.New()
	s.Style = spinnerStyle

	tokens := utils.Readlines("Data/tokens.txt")
	validTokens := make([]string, 0, len(tokens))

	for _, v := range utils.RemoveDupes(tokens) {
		if v != "" && module.IsToken(v) {
			validTokens = append(validTokens, v)
		}
	}

	utils.DestroyFile("Data/tokens.txt")

	for _, v := range validTokens {
		utils.AppendLine("Data/tokens.txt", v, &sync.Mutex{})
	}

	if len(validTokens) < numRows {
		if numRows < 30 {
			numRows = len(validTokens)
		} else {
			numRows = 30
		}
	}

	config.LoadJson("Data/Config.json", &MainConfig)
	go config.WaitForChanges(MainConfig, "Data/Config.json")

	return Model{
		spinner: s,
		mutex:   &sync.Mutex{},
		main: MainMenu{
			Chosen: false,
			Choice: 1,
		},
		cleaner: new(Cleaner),
		results: make([]ResultMsg, numRows),
	}
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}

	if msg, ok := msg.(tea.KeyMsg); ok {
		k := msg.String()
		if k == "q" || k == "ctrl+c" {
			m.Quitting = true
			return m, tea.Quit
		}

		if k == "esc" {
			m.main.Chosen = false

			m.mutex.Lock()
			State = StateMainMenu
			m.mutex.Unlock()

			return m, nil
		}
	}

	switch State {
	case StateMainMenu:
		if !m.main.Chosen {
			return m.updateChoices(msg)
		}

	case StateConfigEditor:
		return m.updateConfigChoices(msg)

	case StateCleaner:
		return m.cleanerUpdate(msg)
	}

	return m, nil
}

func (m Model) View() string {
	if m.Quitting {
		return ""
	}

	switch State {
	case StateCleaner:
		return m.cleanerView()
	}

	if !m.main.Chosen {
		return indent.String(choicesView(m)+"\n\n", 2)
	}

	return m.chosenView()
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(textinput.Blink, m.spinner.Tick)
}
