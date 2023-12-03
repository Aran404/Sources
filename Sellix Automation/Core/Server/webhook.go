package server

import (
	logger "Sellix/Core/Log"
	"net/http"
)

func (l *Listener) ListenForNewPurchases(w http.ResponseWriter, r *http.Request) {

}

func (l *Listener) ServePort(port int) {
	http.HandleFunc("/listener", l.ListenForNewPurchases)

	if err := http.ListenAndServe(":3433", nil); err != nil {
		logger.LogPanic(logger.GetStackTrace(), "Could not serve port 3433. Error: %v", err)
	}
}
