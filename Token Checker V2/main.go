package main

import (
	"os"
	"sync"
	"time"

	auth "github.com/Aran404/Token-Checker/Auth"
	types "github.com/Aran404/Token-Checker/Internal/Types"
	log "github.com/Aran404/Token-Checker/Logger"
	mainmenu "github.com/Aran404/Token-Checker/Tui"
	utils "github.com/Aran404/Token-Checker/Utils"
	tea "github.com/charmbracelet/bubbletea"
)

var (
	Config  types.Config
	Name    string = "Nitro Token Checker"
	Ownerid string = "okG65CdT8i"
	Version string = "1.0"
)

func init() {
	utils.SetTitle("Token Checker | Boostio")

	types.LoadJson("Data/Config.json", &Config)

	auth.Api(Name, Ownerid, Version)
	auth.Init()
	auth.License(Config.License)

	if _, err := os.Stat("./Output"); err == nil {
		date := time.Now().Format("2006-01-02 15-04-05")

		os.Mkdir("Cache/"+date, os.ModePerm)

		if _, err := os.Stat("./Output/matched.txt"); err == nil {
			for _, v := range utils.Readlines("Output/matched.txt") {
				utils.AppendLine("Cache/"+date+"/matched.txt", v, &sync.Mutex{})
			}
		}

		if _, err := os.Stat("./Output/unmatched.txt"); err == nil {
			for _, v := range utils.Readlines("Output/unmatched.txt") {
				utils.AppendLine("Cache/"+date+"/unmatched.txt", v, &sync.Mutex{})
			}
		}

		if err := os.RemoveAll("./Output"); err != nil {
			log.LogPanic(log.GetStackTrace(), "Could not remove output folder. Error: %v", err)
		}
	}

	if err := os.Mkdir("./Output", os.ModePerm); err != nil {
		log.LogPanic(log.GetStackTrace(), "Could not create output folder. Error: %v", err)
	}
}

func main() {
	utils.Clear()
	initialModel := mainmenu.NewModel()

	initialModel.InitConfig()

	p := tea.NewProgram(&initialModel, tea.WithAltScreen())

	initialModel.Program = p

	if _, err := p.Run(); err != nil {
		log.LogPanic(log.GetStackTrace(), "could not start program: %v", err)
	}

}
