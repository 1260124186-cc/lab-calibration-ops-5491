package service

import "testing"

func TestCompletedRunReleasesDispatchCapacity(t *testing.T) {
	lab := NewSeededLaboratory()
	first, err := lab.EnsureDemoCampaign()
	if err != nil {
		t.Fatal(err)
	}
	second, err := lab.CreateCampaign(CreateCampaignInput{Name: "second capacity calibration", Objective: "check second leased slot", InstrumentIDs: first.Run.InstrumentIDs, Priority: 3})
	if err != nil {
		t.Fatalf("second campaign: %v", err)
	}
	if _, err := lab.CompleteRun(first.Run.ID); err != nil {
		t.Fatalf("complete first run: %v", err)
	}
	third, err := lab.CreateCampaign(CreateCampaignInput{Name: "third capacity calibration", Objective: "must receive released slot", InstrumentIDs: second.Run.InstrumentIDs, Priority: 3})
	if err != nil {
		t.Fatalf("third campaign remained blocked after completion: %v", err)
	}
	if third.Run.Phase != "sampling" {
		t.Fatalf("third phase=%s, want sampling", third.Run.Phase)
	}
	if active := lab.SchedulerSnapshot().Active; active != 2 {
		t.Fatalf("active leases=%d, want 2 after releasing one and starting one", active)
	}
}
