package httpapi

import (
 "bytes"; "encoding/json"; "example.com/lab-calibration-ops/internal/service"; "net/http"; "net/http/httptest"; "testing"
)
func TestOperationalReportIncludesRecordedReadings(t *testing.T) {
 lab:=service.NewSeededLaboratory(); server:=New(lab); campaign,err:=lab.EnsureDemoCampaign(); if err!=nil {t.Fatal(err)}
 body,_:=json.Marshal(service.RecordReadingInput{InstrumentID:campaign.Run.InstrumentIDs[0],Metric:"temperature",Value:104,Confidence:0.95})
 request:=httptest.NewRequest(http.MethodPost,"/v1/runs/"+campaign.Run.ID+"/readings",bytes.NewReader(body)); recorded:=httptest.NewRecorder(); server.Handler().ServeHTTP(recorded,request); if recorded.Code!=http.StatusCreated {t.Fatalf("record status=%d",recorded.Code)}
 report:=httptest.NewRequest(http.MethodGet,"/v1/reports/"+campaign.Run.ID,nil); response:=httptest.NewRecorder(); server.Handler().ServeHTTP(response,report); if response.Code!=http.StatusOK {t.Fatalf("report status=%d body=%s",response.Code,response.Body.String())}
 var result struct { Summary struct { ReadingCount int `json:"reading_count"` } `json:"summary"` }; if err:=json.NewDecoder(response.Body).Decode(&result);err!=nil {t.Fatal(err)}; if result.Summary.ReadingCount!=1 {t.Fatalf("report must include the recorded reading, got %d",result.Summary.ReadingCount)}
}
