package httpapi

import (
	"example.com/lab-calibration-ops/internal/service"
	"net/http"
)

type Server struct {
	lab *service.Laboratory
	mux *http.ServeMux
}

func New(lab *service.Laboratory) *Server {
	server := &Server{lab: lab, mux: http.NewServeMux()}
	server.routes()
	return server
}
func (s *Server) Handler() http.Handler { return s.recover(s.mux) }
func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.health)
	s.mux.HandleFunc("GET /v1/instruments", s.listInstruments)
	s.mux.HandleFunc("POST /v1/instruments", s.createInstrument)
	s.mux.HandleFunc("POST /v1/campaigns", s.createCampaign)
	s.mux.HandleFunc("GET /v1/campaigns", s.listCampaigns)
	s.mux.HandleFunc("POST /v1/runs/{id}/readings", s.recordReading)
	s.mux.HandleFunc("GET /v1/runs/{id}", s.getRun)
	s.mux.HandleFunc("POST /v1/runs/{id}/complete", s.completeRun)
	s.mux.HandleFunc("POST /v1/demo/campaign", s.demoCampaign)
	s.mux.HandleFunc("POST /v1/demo/reading", s.demoReading)
	s.mux.HandleFunc("POST /v1/demo/complete", s.demoComplete)
	s.mux.HandleFunc("POST /v1/alerts/{id}/acknowledge", s.acknowledgeAlert)
	s.mux.HandleFunc("GET /v1/reports/{id}", s.report)
}
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "counts": s.lab.Counts(), "scheduler": s.lab.SchedulerSnapshot()})
}
