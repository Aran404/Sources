package tui

import (
	"encoding/json"
	"fmt"
	"reflect"

	config "github.com/Aran404/Token-Checker/Config"
	log "github.com/Aran404/Token-Checker/Logger"
	utils "github.com/Aran404/Token-Checker/Utils"
	tea "github.com/charmbracelet/bubbletea"
)

var (
	KeyNames = map[string]string{
		"RemoveGuilds":      "Remove Guilds",
		"RemoveFriends":     "Remove Friends",
		"RemoveDms":         "Remove DMs",
		"RemovePfp":         "Remove PFP",
		"RemoveBio":         "Remove Bio",
		"RemoveBanner":      "Remove Banner",
		"RemoveStatus":      "Remove Status",
		"RemovePronouns":    "Remove Pronouns",
		"RemovePM":          "Remove Payment Methods",
		"RemoveConnections": "Remove Connections",
		"RemoveHypesquad":   "Remove Hypesquad",
		"RemoveAuths":       "Remove Authorized Apps",
	}
)

func (m *Model) InitConfig() {
	var Settings config.Settings

	config.LoadJson("Data/settings.json", &Settings)

	values := reflect.ValueOf(&Settings).Elem()

	m.config = new(Config)

	for i := 0; i < values.NumField(); i++ {
		_, ok := KeyNames[values.Type().Field(i).Name]

		if !ok {
			continue
		}

		m.config.Choices = append(m.config.Choices, struct {
			S        string
			Selected bool
		}{
			values.Type().Field(i).Name,
			values.Field(i).Interface().(bool),
		})
	}
}

func (m *Model) updateConfigChoices(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "up", "k":
			if m.config.Cursor > 0 {
				m.config.Cursor--
			}

		case "down", "j":
			if m.config.Cursor < len(m.config.Choices)-1 {
				m.config.Cursor++
			}

		case "enter":
			ok := m.config.Choices[m.config.Cursor].Selected

			m.config.Choices[m.config.Cursor].Selected = !ok

		case "ctrl+a":
			for n := range m.config.Choices {
				m.config.Choices[n].Selected = true
			}

		case "ctrl+s", "s":
			settings := new(config.Settings)

			for _, n := range m.config.Choices {
				switch KeyNames[n.S] {
				case "Remove Guilds":
					settings.RemoveGuilds = n.Selected
				case "Remove Friends":
					settings.RemoveFriends = n.Selected
				case "Remove DMs":
					settings.RemoveDms = n.Selected
				case "Remove PFP":
					settings.RemovePfp = n.Selected
				case "Remove Bio":
					settings.RemoveBio = n.Selected
				case "Remove Banner":
					settings.RemoveBanner = n.Selected
				case "Remove Status":
					settings.RemoveStatus = n.Selected
				case "Remove Pronouns":
					settings.RemovePronouns = n.Selected
				case "Remove Payment Methods":
					settings.RemovePM = n.Selected
				case "Remove Hypesquad":
					settings.RemoveHypesquad = n.Selected
				case "Remove Authorized Apps":
					settings.RemoveAuths = n.Selected
				case "Remove Connections":
					settings.RemoveConnections = n.Selected
				}
			}

			bytes, err := json.MarshalIndent(settings, "", "    ")

			if err != nil {
				log.LogPanic(log.GetStackTrace(), err.Error())
			}

			utils.DumpJSON("Data/Settings.json", bytes)
		}
	}

	return m, nil
}

func (m Model) configView() string {
	s := colorFg("    \n    Config", "#00FFFF") + "\n\n"

	for i, choice := range m.config.Choices {
		checked := " "
		choiceString := KeyNames[choice.S]
		cursorColor := "212"

		if choice.Selected {
			checked = colorFg("x", "#ff1200")
		}

		if m.config.Cursor == i {
			row := fmt.Sprintf("[%s] %s\n", colorFg(checked, cursorColor), colorFg(choiceString, cursorColor))
			s += row
		} else {
			choiceString = colorFg(choiceString, "#b5edff")

			row := fmt.Sprintf("[%s] %s\n", checked, choiceString)
			s += row
		}
	}

	s += "\n"
	s += subtle("ctrl+c: quit") + dot + subtle("ctrl+s: save") + dot + subtle("esc: back") + dot + colorFg("ctrl+a: select all", "#42d7f5")

	return s
}
