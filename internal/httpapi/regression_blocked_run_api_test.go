package httpapi

import (
	"bytes"
	"encoding/json"
	"example.com/lab-calibration-ops/internal/service"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCriticalAlertBlocksRunAsTerminalStateAPI(t *testing.T) {
	lab := service.NewSeededLaboratory()
	server := New(lab)
	campaign, err := lab.EnsureDemoCampaign()
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(service.RecordReadingInput{InstrumentID: campaign.Run.InstrumentIDs[0], Metric: "temperature", Value: 160, Confidence: .95})
	if err != nil {
		t.Fatal(err)
	}
	reading := httptest.NewRecorder()
	server.Handler().ServeHTTP(reading, httptest.NewRequest(http.MethodPost, "/v1/runs/"+campaign.Run.ID+"/readings", bytes.NewReader(body)))
	if reading.Code != http.StatusCreated {
		t.Fatalf("reading status=%d body=%s", reading.Code, reading.Body.String())
	}
	complete := httptest.NewRecorder()
	server.Handler().ServeHTTP(complete, httptest.NewRequest(http.MethodPost, "/v1/runs/"+campaign.Run.ID+"/complete", nil))
	if complete.Code != http.StatusBadRequest {
		t.Fatalf("complete status=%d body=%s", complete.Code, complete.Body.String())
	}
	result := httptest.NewRecorder()
	server.Handler().ServeHTTP(result, httptest.NewRequest(http.MethodGet, "/v1/runs/"+campaign.Run.ID, nil))
	var got struct {
		Run struct {
			Phase string `json:"phase"`
		} `json:"run"`
	}
	if err := json.NewDecoder(result.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Run.Phase != "blocked" {
		t.Fatalf("run phase=%s", got.Run.Phase)
	}
}
