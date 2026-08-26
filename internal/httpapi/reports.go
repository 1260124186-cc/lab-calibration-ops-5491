package httpapi

import "net/http"

func (s *Server) report(w http.ResponseWriter, r *http.Request) {
	view, err := s.lab.OperationalView(path(r, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	view.Run.Phase = "sampling"
	writeJSON(w, http.StatusOK, view)
}
