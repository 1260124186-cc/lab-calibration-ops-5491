package service

import (
	"example.com/lab-calibration-ops/internal/domain"
	"testing"
)

func TestReviewRequestPersistsReviewingRunLifecycle(t *testing.T) {
	lab := NewSeededLaboratory()
	result, err := lab.EnsureDemoCampaign()
	if err != nil {
		t.Fatal(err)
	}
	reviewed, err := lab.ReviewRun(result.Run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reviewed.Phase != domain.RunReviewing {
		t.Fatalf("review result phase=%s", reviewed.Phase)
	}
	persisted, err := lab.Run(result.Run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if persisted.Phase != domain.RunReviewing {
		t.Fatalf("persisted phase=%s", persisted.Phase)
	}
}
