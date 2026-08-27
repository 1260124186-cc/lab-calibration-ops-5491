package httpapi

import (
	"bytes"
	"encoding/json"
	"example.com/lab-calibration-ops/internal/service"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestThirdCampaignIsRejectedWhenSlotsAreLeased(t *testing.T) {
	lab := service.NewSeededLaboratory(); server := New(lab); ids := lab.ReadyInstrumentIDs()
	for _, name := range []string{"capacity one", "capacity two", "capacity three"} {
		body, _ := json.Marshal(service.CreateCampaignInput{Name: name, Objective: "exercise scheduler capacity", InstrumentIDs: ids[:2], Priority: 3})
		response := httptest.NewRecorder()
		server.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/v1/campaigns", bytes.NewReader(body)))
		if name == "capacity three" && response.Code == http.StatusCreated { t.Fatalf("third status=%d body=%s", response.Code, response.Body.String()) }
		if name != "capacity three" && response.Code != http.StatusCreated { t.Fatalf("%s status=%d", name, response.Code) }
	}
}
