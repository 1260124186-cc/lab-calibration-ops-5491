package service

import "example.com/lab-calibration-ops/internal/domain"

func Seed(l *Laboratory) {
	samples := []CreateInstrumentInput{{Name: "Thermal chamber A", Capabilities: []string{"thermal", "pressure"}, Baseline: 100}, {Name: "Optical bench B", Capabilities: []string{"optical", "spectral"}, Baseline: 60}, {Name: "Pressure manifold C", Capabilities: []string{"pressure"}, Baseline: 80}}
	for _, sample := range samples {
		_, _ = l.CreateInstrument(sample)
	}
}
func NewSeededLaboratory() *Laboratory { lab := NewLaboratory(); lab.Seed(); return lab }
func (l *Laboratory) EnsureDemoCampaign() (CampaignResult, error) {
	ids := l.ReadyInstrumentIDs()
	if len(ids) > 2 {
		ids = ids[:2]
	}
	return l.CreateCampaign(CreateCampaignInput{Name: domain.NewID("demo-alignment"), Objective: "verify stable baseline across instruments", InstrumentIDs: ids, Priority: 3})
}
func (l *Laboratory) DemoAvailable() bool { return len(l.ReadyInstrumentIDs()) >= 2 }
