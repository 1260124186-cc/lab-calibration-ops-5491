package httpapi

import "net/http"

func (s *Server) acknowledgeAlert(w http.ResponseWriter, r *http.Request) {
	alert, err := s.lab.AcknowledgeAlert(path(r, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	state := "acknowledged"
	if alert.Severe() {
		state = "acknowledged-critical"
	}
	writeJSON(w, http.StatusOK, map[string]any{"alert": alert, "state": state, "run_alerts": s.lab.AlertsForRun(alert.RunID)})
}
