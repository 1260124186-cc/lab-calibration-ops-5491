package domain

import (
	"sort"
	"time"
)

type CampaignState string

const (
	CampaignDraft     CampaignState = "draft"
	CampaignQueued    CampaignState = "queued"
	CampaignActive    CampaignState = "active"
	CampaignCompleted CampaignState = "completed"
	CampaignCanceled  CampaignState = "canceled"
)

type Campaign struct {
	ID            string        `json:"id"`
	Name          string        `json:"name"`
	Objective     string        `json:"objective"`
	InstrumentIDs []string      `json:"instrument_ids"`
	Priority      int           `json:"priority"`
	State         CampaignState `json:"state"`
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
}

func NewCampaign(name, objective string, instrumentIDs []string, priority int) (Campaign, error) {
	safeName, err := RequireText("name", name, 120)
	if err != nil {
		return Campaign{}, err
	}
	safeObjective, err := RequireText("objective", objective, 300)
	if err != nil {
		return Campaign{}, err
	}
	ids := uniqueIDs(instrumentIDs)
	if len(ids) == 0 {
		return Campaign{}, Invalid("instrument_ids", "must not be empty")
	}
	if priority < 1 || priority > 5 {
		return Campaign{}, Invalid("priority", "must be between 1 and 5")
	}
	now := time.Now().UTC()
	return Campaign{ID: NewID("cam"), Name: safeName, Objective: safeObjective, InstrumentIDs: ids, Priority: priority, State: CampaignDraft, CreatedAt: now, UpdatedAt: now}, nil
}

func (c *Campaign) Queue() error    { return c.transition(CampaignQueued, CampaignDraft) }
func (c *Campaign) Activate() error { return c.transition(CampaignActive, CampaignQueued) }
func (c *Campaign) Complete() error { return c.transition(CampaignCompleted, CampaignActive) }
func (c *Campaign) Cancel() error {
	if c.State == CampaignCompleted || c.State == CampaignCanceled {
		return ErrConflict
	}
	c.State = CampaignCanceled
	c.UpdatedAt = time.Now().UTC()
	return nil
}
func (c *Campaign) transition(next CampaignState, allowed CampaignState) error {
	if c.State != allowed {
		return ErrConflict
	}
	c.State = next
	c.UpdatedAt = time.Now().UTC()
	return nil
}
func uniqueIDs(ids []string) []string {
	seen := map[string]struct{}{}
	for _, id := range ids {
		if id != "" {
			seen[id] = struct{}{}
		}
	}
	values := make([]string, 0, len(seen))
	for id := range seen {
		values = append(values, id)
	}
	sort.Strings(values)
	return values
}
