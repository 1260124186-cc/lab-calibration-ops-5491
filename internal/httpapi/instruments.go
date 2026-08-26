package httpapi

import (
	"example.com/lab-calibration-ops/internal/service"
	"net/http"
)

func (s *Server) listInstruments(w http.ResponseWriter, r *http.Request) {
	values := s.lab.ListInstruments(query(r, "status"), query(r, "capability"))
	writeJSON(w, http.StatusOK, map[string]any{"items": values, "count": len(values)})
}
func (s *Server) createInstrument(w http.ResponseWriter, r *http.Request) {
	var input service.CreateInstrumentInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, err)
		return
	}
	instrument, err := s.lab.CreateInstrument(input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"instrument": instrument, "ready_ids": s.lab.ReadyInstrumentIDs()})
}
