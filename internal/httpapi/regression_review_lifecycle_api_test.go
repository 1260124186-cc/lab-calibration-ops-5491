package httpapi

import (
	"encoding/json"
	"example.com/lab-calibration-ops/internal/service"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestReportAPIShowsReviewingAfterReviewRequest(t *testing.T) {
	lab := service.NewSeededLaboratory()
	result, err := lab.EnsureDemoCampaign()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lab.ReviewRun(result.Run.ID); err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	New(lab).Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/v1/reports/"+result.Run.ID, nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	var payload struct { Run struct { Phase string `json:"phase"` } `json:"run"` }
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Run.Phase != "reviewing" {
		t.Fatalf("report phase=%s", payload.Run.Phase)
	}
}
