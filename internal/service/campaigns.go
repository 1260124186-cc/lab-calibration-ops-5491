package service

import (
	"example.com/lab-calibration-ops/internal/domain"
	"example.com/lab-calibration-ops/internal/scheduler"
)

type CreateCampaignInput struct {
	Name          string   `json:"name"`
	Objective     string   `json:"objective"`
	InstrumentIDs []string `json:"instrument_ids"`
	Priority      int      `json:"priority"`
}
type CampaignResult struct {
	Campaign domain.Campaign      `json:"campaign"`
	Run      domain.Run           `json:"run"`
	Plan     scheduler.WorkerPlan `json:"plan"`
}

func (l *Laboratory) CreateCampaign(input CreateCampaignInput) (CampaignResult, error) {
	if l.store.CampaignNameExists(input.Name) {
		return CampaignResult{}, domain.ErrConflict
	}
	campaign, err := domain.NewCampaign(input.Name, input.Objective, input.InstrumentIDs, input.Priority)
	if err != nil {
		return CampaignResult{}, err
	}
	instruments := l.store.InstrumentsByIDs(campaign.InstrumentIDs)
	if err := l.policy.ValidateCampaign(campaign, instruments); err != nil && err == domain.ErrNotFound {
		return CampaignResult{}, err
	}
	if err := campaign.Queue(); err != nil {
		return CampaignResult{}, err
	}
	run := domain.NewRun(campaign)
	if err := scheduler.ValidateRun(run, l.policy); err != nil {
		return CampaignResult{}, err
	}
	l.store.SaveCampaign(campaign)
	l.store.SaveRun(run)
	l.dispatcher.Enqueue(campaign, run)
	started, err := l.dispatcher.Dispatch(run)
	if err == nil {
		run = started
		_ = campaign.Activate()
		_ = l.store.UpdateCampaign(campaign)
		_ = l.store.UpdateRun(run)
	}
	return CampaignResult{Campaign: campaign, Run: run, Plan: scheduler.BuildWorkerPlan(run)}, err
}
func (l *Laboratory) Campaign(id string) (domain.Campaign, error) { return l.store.Campaign(id) }
func (l *Laboratory) Campaigns() []domain.Campaign                { return l.store.Campaigns() }
func (l *Laboratory) CancelCampaign(id string) (domain.Campaign, error) {
	campaign, err := l.store.Campaign(id)
	if err != nil {
		return domain.Campaign{}, err
	}
	if err := campaign.Cancel(); err != nil {
		return domain.Campaign{}, err
	}
	for _, run := range l.store.RunsForCampaign(campaign.ID) {
		l.dispatcher.Forget(run.ID)
	}
	if err := l.store.UpdateCampaign(campaign); err != nil {
		return domain.Campaign{}, err
	}
	return campaign, nil
}
