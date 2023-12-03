package tui

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	config "github.com/Aran404/Token-Checker/Config"
	cleaner "github.com/Aran404/Token-Checker/Internal/Cleaner"
	types "github.com/Aran404/Token-Checker/Internal/Types"
	logger "github.com/Aran404/Token-Checker/Logger"
	utils "github.com/Aran404/Token-Checker/Utils"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/muesli/reflow/indent"
)

const (
	TypeSuccess = 1 << iota
	TypeError
)

func (r ResultMsg) String() string {
	if r.duration == 0 {
		return dotStyle.Render(strings.Repeat(".", 30))
	}

	var Msg string

	switch r.status {
	case TypeSuccess:
		portion2 := colorFg("Cleaned ", "#F7AEF8")
		portion3 := colorFg("-> ", "#F4F4ED")
		portion4 := colorFg(r.msg, "#B388EB")

		Msg = portion2 + portion3 + portion4

	case TypeError:
		portion4 := colorFg(r.msg, "#EB4511")

		Msg = portion4
	}

	return fmt.Sprintf("%v %v", Msg, durationStyle.Render(r.duration.String()))
}

func (m *Model) cleanerUpdate(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		m.Quitting = true
		return m, tea.Quit

	case ResultMsg:
		if len(m.results) >= 1 {
			m.mutex.Lock()
			m.results = append(m.results[1:], msg)
			m.mutex.Unlock()
		}

		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	default:
		return m, nil
	}
}

func (m *Model) cleanerView() string {
	var s string

	if m.Quitting {
		s += "Shutdown."
	} else {
		if m.cleaner.cleaned+m.cleaner.errors == int64(len(m.cleaner.tokens)) {
			s += colorFg(fmt.Sprintf(" \nFinished Cleaning - %v/%v", m.cleaner.cleaned, len(m.cleaner.tokens)), "#29f2c0")
		} else {
			s += fmt.Sprintf(" \n%v Cleaning Token - %v/%v", m.spinner.View(), m.cleaner.cleaned, len(m.cleaner.tokens))
		}
	}

	s += "\n\n"

	for _, res := range m.results {
		s += res.String() + "\n"
	}

	if !m.Quitting {
		s += helpStyle.Render("Press any key to exit")
	}

	if m.Quitting {
		s += "\n"
	}

	s = indent.String(s, 2)

	return appStyle.Render(s)
}

func (m *Model) GetStatus(s string) bool {
	for _, v := range m.config.Choices {
		if strings.Contains(v.S, s) {
			return v.Selected
		}
	}

	return false
}

func (m *Model) startChecker() {
	var (
		Wg    = &sync.WaitGroup{}
		Guard = make(chan struct{}, MainConfig.MaxThreads)
	)

	m.mutex.Lock()
	m.cleaner.tokens = utils.Readlines("Data/tokens.txt")
	m.mutex.Unlock()

	m.cleaner.start = time.Now()
	m.cleaner.proxies = utils.NewFromFile("Data/proxies.txt")
	types.LoadJson("Data/Config.json", &m.cleaner.config)

	var Settings = config.Settings{
		RemoveGuilds:      m.GetStatus("Guilds"),
		RemoveFriends:     m.GetStatus("Friends"),
		RemoveDms:         m.GetStatus("Dms"),
		RemovePfp:         m.GetStatus("PFP") || m.GetStatus("Pfp"),
		RemoveBio:         m.GetStatus("Bio"),
		RemoveBanner:      m.GetStatus("Banner"),
		RemoveStatus:      m.GetStatus("Status"),
		RemoveAuths:       m.GetStatus("Authorized"),
		RemoveConnections: m.GetStatus("Connections"),
		RemovePronouns:    m.GetStatus("Pronouns"),
		RemovePM:          m.GetStatus("PM"),
		RemoveHypesquad:   m.GetStatus("Hypesquad"),
	}

	if err := cleaner.SetBuildNumber(); err != nil {
		logger.LogMessages(logger.Error, err.Error(), logger.GetStackTrace())
		cleaner.BuildNumber = "250597"
	}

	for _, token := range m.cleaner.tokens {
		Wg.Add(1)
		Guard <- struct{}{}
		go func(token string) {
			defer func() {
				Wg.Done()
				<-Guard
			}()

			start := time.Now()

			var Proxy string

			if m.cleaner.config.UseProxies && len(m.cleaner.proxies.Data) >= 1 {
				Proxy = m.cleaner.proxies.Next()
			}

			instance, err := cleaner.NewTokenInstance(token, Proxy)

			if err != nil {
				atomic.AddInt64(&m.cleaner.errors, 1)

				logger.LogMessages(logger.Error, err.Error(), logger.GetStackTrace())

				msg := ResultMsg{
					msg:      err.Error(),
					status:   TypeError,
					duration: time.Since(start),
				}

				m.Send(msg)

				return
			}

			if err := instance.Clean(&Settings); err != nil {
				atomic.AddInt64(&m.cleaner.errors, 1)

				logger.LogMessages(logger.Error, err.Error(), logger.GetStackTrace())

				msg := ResultMsg{
					msg:      err.Error(),
					status:   TypeError,
					duration: time.Since(start),
				}

				m.Send(msg)

				return
			}

			atomic.AddInt64(&m.cleaner.cleaned, 1)

			msg := ResultMsg{
				msg: strings.Split(func() string {
					if strings.Contains(token, ":") {
						return strings.Split(token, ":")[2]
					}

					return token
				}(), ".")[0] + ".**.****",
				status:   TypeSuccess,
				duration: time.Since(start),
			}

			m.Send(msg)

			utils.AppendLine("Output/cleaned.txt", token, m.mutex)

			m.mutex.Lock()
			utils.DeleteLine("Data/tokens.txt", token)
			m.mutex.Unlock()

		}(token)
	}
}
