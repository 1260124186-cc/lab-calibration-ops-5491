package httpapi

import (
	"bytes"
	"example.com/lab-calibration-ops/internal/service"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAcknowledgedAlertCompletionAPI(t *testing.T) {
	lab := service.NewSeededLaboratory()
	result, err := lab.EnsureDemoCampaign()
	if err != nil {
		t.Fatal(err)
	}
	reading, err := lab.RecordReading(result.Run.ID, service.RecordReadingInput{InstrumentID: result.Run.InstrumentIDs[0], Metric: "temperature", Value: 160, Confidence: .95})
	if err != nil {
		t.Fatal(err)
	}
	h := New(lab).Handler()
	ack := httptest.NewRecorder()
	h.ServeHTTP(ack, httptest.NewRequest(http.MethodPost, "/v1/alerts/"+reading.Alert.ID+"/acknowledge", nil))
	if ack.Code != http.StatusOK {
		t.Fatalf("ack=%d", ack.Code)
	}
	complete := httptest.NewRecorder()
	h.ServeHTTP(complete, httptest.NewRequest(http.MethodPost, "/v1/runs/"+result.Run.ID+"/complete", bytes.NewReader(nil)))
	if complete.Code != http.StatusOK {
		t.Fatalf("complete=%d", complete.Code)
	}
}
