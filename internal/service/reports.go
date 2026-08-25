package service

import "example.com/lab-calibration-ops/internal/domain"

func (l *Laboratory) CompleteRun(id string) (domain.RunSummary, error) {
	run, err := l.store.Run(id)
	if err != nil {
		return domain.RunSummary{}, err
	}
	if run.Phase == domain.RunSampling {
		if err := run.BeginReview(); err != nil {
			return domain.RunSummary{}, err
		}
	}
	if run.Phase != domain.RunReviewing {
		return domain.RunSummary{}, domain.ErrConflict
	}
	if l.HasOpenCriticalAlert(run.ID) {
		run.Block("critical alert requires acknowledgement")
		_ = l.store.UpdateRun(run)
		_ = l.dispatcher.Release(run)
		return domain.NewSummary(run, l.store.Readings(run.ID), l.store.AlertsForRun(run.ID)), domain.ErrBlocked
	}
	if err := run.Finish(); err != nil {
		return domain.RunSummary{}, err
	}
	if err := l.store.UpdateRun(run); err != nil {
		return domain.RunSummary{}, err
	}
	_ = l.dispatcher.Release(run)
	campaign, err := l.store.Campaign(run.CampaignID)
	if err == nil && campaign.State == domain.CampaignActive {
		_ = campaign.Complete()
		_ = l.store.UpdateCampaign(campaign)
	}
	return domain.NewSummary(run, l.store.Readings(run.ID), l.store.AlertsForRun(run.ID)), nil
}
func (l *Laboratory) Report(runID string) (domain.RunSummary, error) {
	run, err := l.store.Run(runID)
	if err != nil {
		return domain.RunSummary{}, err
	}
	return domain.NewSummary(run, l.store.Readings(runID), l.store.AlertsForRun(runID)), nil
}
func (l *Laboratory) CanComplete(runID string) bool {
	run, err := l.store.Run(runID)
	return err == nil && !l.HasOpenCriticalAlert(runID) && !run.Terminal()
}
func (l *Laboratory) ReleaseRun(runID string) error {
	run, err := l.store.Run(runID)
	if err != nil {
		return err
	}
	return l.dispatcher.Release(run)
}
