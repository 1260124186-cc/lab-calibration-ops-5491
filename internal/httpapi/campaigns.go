package httpapi

import (
	"example.com/lab-calibration-ops/internal/service"
	"net/http"
)

func (s *Server) createCampaign(w http.ResponseWriter, r *http.Request) {
	var input service.CreateCampaignInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, err)
		return
	}
	result, err := s.lab.CreateCampaign(input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"campaign": result.Campaign, "run": result.Run, "plan": result.Plan, "scheduler": s.lab.SchedulerSnapshot()})
}
func (s *Server) listCampaigns(w http.ResponseWriter, r *http.Request) {
	values := s.lab.Campaigns()
	writeJSON(w, http.StatusOK, map[string]any{"items": values, "count": len(values)})
}
