package httpapi

import (
	"net/http"

	"example.com/lab-calibration-ops/internal/service"
)

func demoLab() *service.Laboratory { return service.NewSeededLaboratory() }

func (s *Server) demoCampaign(w http.ResponseWriter, r *http.Request) {
	result, err := demoLab().EnsureDemoCampaign()
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (s *Server) demoReading(w http.ResponseWriter, r *http.Request) {
	lab := demoLab()
	result, err := lab.EnsureDemoCampaign()
	if err != nil {
		writeError(w, err)
		return
	}
	reading, err := lab.RecordReading(result.Run.ID, service.RecordReadingInput{InstrumentID: result.Run.InstrumentIDs[0], Metric: "temperature", Value: 114, Confidence: 0.95})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, reading)
}

func (s *Server) demoComplete(w http.ResponseWriter, r *http.Request) {
	lab := demoLab()
	result, err := lab.EnsureDemoCampaign()
	if err != nil {
		writeError(w, err)
		return
	}
	summary, err := lab.CompleteRun(result.Run.ID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}
