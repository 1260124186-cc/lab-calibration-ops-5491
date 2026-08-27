package httpapi

import (
	"bytes"
	"encoding/json"
	"example.com/lab-calibration-ops/internal/service"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRunDetailsReturnsSubmittedReading(t *testing.T) {
	lab := service.NewSeededLaboratory()
	created, err := lab.EnsureDemoCampaign()
	if err != nil {
		t.Fatal(err)
	}
	server := New(lab)
	body, err := json.Marshal(service.RecordReadingInput{InstrumentID: created.Run.InstrumentIDs[0], Metric: "temperature", Value: 101, Confidence: 0.95})
	if err != nil {
		t.Fatal(err)
	}
	record := httptest.NewRecorder()
	server.Handler().ServeHTTP(record, httptest.NewRequest(http.MethodPost, "/v1/runs/"+created.Run.ID+"/readings", bytes.NewReader(body)))
	if record.Code != http.StatusCreated {
		t.Fatalf("record status=%d body=%s", record.Code, record.Body.String())
	}
	details := httptest.NewRecorder()
	server.Handler().ServeHTTP(details, httptest.NewRequest(http.MethodGet, "/v1/runs/"+created.Run.ID, nil))
	var response struct { Readings []struct{ RunID string `json:"run_id"` } `json:"readings"`; Metrics struct{ ReadingCount int `json:"reading_count"` } `json:"metrics"` }
	if err := json.NewDecoder(details.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}
	if response.Metrics.ReadingCount != 1 || len(response.Readings) != 1 || response.Readings[0].RunID != created.Run.ID {
		t.Fatalf("metrics=%d readings=%d run_id=%q", response.Metrics.ReadingCount, len(response.Readings), response.Readings[0].RunID)
	}
}
