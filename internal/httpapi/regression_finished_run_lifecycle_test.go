package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example.com/lab-calibration-ops/internal/service"
)

func TestCompletedRunPersistsFinishedAtAPI(t *testing.T) {
	lab := service.NewSeededLaboratory()
	result, err := lab.EnsureDemoCampaign()
	if err != nil {
		t.Fatal(err)
	}
	server := New(lab)
	complete := httptest.NewRecorder()
	server.Handler().ServeHTTP(complete, httptest.NewRequest(http.MethodPost, "/v1/runs/"+result.Run.ID+"/complete", nil))
	if complete.Code != http.StatusOK {
		t.Fatalf("complete status=%d body=%s", complete.Code, complete.Body.String())
	}
	detail := httptest.NewRecorder()
	server.Handler().ServeHTTP(detail, httptest.NewRequest(http.MethodGet, "/v1/runs/"+result.Run.ID, nil))
	if detail.Code != http.StatusOK {
		t.Fatalf("detail status=%d body=%s", detail.Code, detail.Body.String())
	}
	var payload struct {
		Run struct {
			FinishedAt time.Time `json:"finished_at"`
		} `json:"run"`
	}
	if err := json.Unmarshal(detail.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Run.FinishedAt.IsZero() {
		t.Fatal("completed run did not persist finished_at")
	}
}
