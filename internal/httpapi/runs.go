package httpapi

import (
	"example.com/lab-calibration-ops/internal/service"
	"net/http"
)

func (s *Server) recordReading(w http.ResponseWriter, r *http.Request) {
	var input service.RecordReadingInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, err)
		return
	}
	result, err := s.lab.RecordReading(path(r, "id"), input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}
func (s *Server) getRun(w http.ResponseWriter, r *http.Request) {
	run, err := s.lab.Run(path(r, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"run": run, "readings": s.lab.RecentReadings(run.ID, run.DetailLimit()), "metrics": s.lab.Metrics(run.CampaignID)})
}
func (s *Server) completeRun(w http.ResponseWriter, r *http.Request) {
	summary, err := s.lab.CompleteRun(path(r, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"summary": summary, "can_complete": s.lab.CanComplete(summary.RunID)})
}
