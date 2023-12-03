package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/muesli/reflow/indent"
)

func (m *Model) updateChoices(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "j", "down":
			m.main.Choice++

			if m.main.Choice > 2 {
				m.main.Choice = 2
			}

		case "k", "up":
			m.main.Choice--
			if m.main.Choice <= 1 {
				m.main.Choice = 1
			}

		case "enter":
			m.main.Chosen = true
			return m, nil

		case "esc":
			m.main.Chosen = false

			m.mutex.Lock()
			State = StateMainMenu
			m.mutex.Unlock()

			return m, nil
		}
	}

	return m, nil
}

func choicesView(m Model) string {
	c := m.main.Choice
	title := strings.Repeat("\n", 1) + colorFg("    Modules", "#00FFFF")

	tpl := "%s\n"
	tpl += subtle("ctrl+c: quit")

	choices := fmt.Sprintf(
		"%s\n\n%s\n%s\n",
		title,
		checkbox("Config Editor", c == int(StateConfigEditor)),
		checkbox("Start Cleaner", c == int(StateCleaner)),
	)

	return fmt.Sprintf(tpl, choices)
}

func (m *Model) chosenView() string {
	var msg string

	switch m.main.Choice {
	case 1:
		m.mutex.Lock()
		State = StateConfigEditor
		m.mutex.Unlock()

		msg = indent.String(m.configView()+"\n\n", 2)

	case 2:
		m.mutex.Lock()
		State = StateCleaner
		m.mutex.Unlock()

		msg = indent.String(m.cleanerView()+"\n\n", 2)

		go m.startChecker()
	}

	return msg + "\n\n"
}
