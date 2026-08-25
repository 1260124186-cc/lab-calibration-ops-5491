package service
import "testing"
func TestOperationalViewCountsReadingsForRequestedRun(t *testing.T) { lab:=NewSeededLaboratory(); campaign,err:=lab.EnsureDemoCampaign();if err!=nil{t.Fatal(err)};_,err=lab.RecordReading(campaign.Run.ID,RecordReadingInput{InstrumentID:campaign.Run.InstrumentIDs[0],Metric:"temperature",Value:104,Confidence:0.95});if err!=nil{t.Fatal(err)};view,err:=lab.OperationalView(campaign.Run.ID);if err!=nil{t.Fatal(err)};if view.Summary.ReadingCount!=1{t.Fatalf("expected one report reading, got %d",view.Summary.ReadingCount)} }
