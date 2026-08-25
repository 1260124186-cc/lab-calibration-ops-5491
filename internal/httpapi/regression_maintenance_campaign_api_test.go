package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/lab-calibration-ops/internal/domain"
	"example.com/lab-calibration-ops/internal/service"
)

func TestMaintenanceInstrumentCampaignAPIIsBlocked(t *testing.T) {
	lab := service.NewSeededLaboratory()
	ids := lab.ReadyInstrumentIDs()
	if len(ids) < 2 { t.Fatal("expected seeded instruments") }
	if _, err := lab.SetInstrumentStatus(ids[0], domain.InstrumentMaintenance); err != nil { t.Fatal(err) }
	body, err := json.Marshal(service.CreateCampaignInput{Name: "maintenance api guard", Objective: "reject unavailable equipment", InstrumentIDs: []string{ids[0], ids[1]}, Priority: 3})
	if err != nil { t.Fatal(err) }
	response := httptest.NewRecorder()
	New(lab).Handler().ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/v1/campaigns", bytes.NewReader(body)))
	if response.Code != http.StatusBadRequest { t.Fatalf("status=%d body=%s", response.Code, response.Body.String()) }
}
