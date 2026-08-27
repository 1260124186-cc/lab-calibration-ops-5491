package httpapi

import (
	"fmt"
	"net/http"
)

func (s *Server) recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": fmt.Sprint(recovered)})
			}
		}()
		next.ServeHTTP(w, r)
	})
}
