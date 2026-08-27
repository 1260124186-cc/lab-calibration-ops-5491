package service
import "testing"
func TestRecentReadingsHandlesWindowLargerThanAvailableSamples(t *testing.T) {lab:=NewSeededLaboratory();campaign,err:=lab.EnsureDemoCampaign();if err!=nil{t.Fatal(err)};_,err=lab.RecordReading(campaign.Run.ID,RecordReadingInput{InstrumentID:campaign.Run.InstrumentIDs[0],Metric:"temperature",Value:104,Confidence:0.95});if err!=nil{t.Fatal(err)};defer func(){if recovered:=recover();recovered!=nil{t.Fatalf("recent readings panicked: %v",recovered)}}();if got:=lab.RecentReadings(campaign.Run.ID,20);len(got)!=1{t.Fatalf("expected one reading, got %d",len(got))}}
