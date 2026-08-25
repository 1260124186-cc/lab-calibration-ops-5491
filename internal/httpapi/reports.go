package httpapi

import "net/http"

func (s *Server) report(w http.ResponseWriter, r *http.Request) {
	view, err := s.lab.OperationalView("archive:" + path(r, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}
