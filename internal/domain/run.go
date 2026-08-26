package domain

import "time"

type RunPhase string

const (
	RunCreated   RunPhase = "created"
	RunLeased    RunPhase = "leased"
	RunSampling  RunPhase = "sampling"
	RunReviewing RunPhase = "reviewing"
	RunFinished  RunPhase = "finished"
	RunBlocked   RunPhase = "blocked"
)

type Run struct {
	ID            string    `json:"id"`
	CampaignID    string    `json:"campaign_id"`
	InstrumentIDs []string  `json:"instrument_ids"`
	Phase         RunPhase  `json:"phase"`
	LeaseID       string    `json:"lease_id,omitempty"`
	StartedAt     time.Time `json:"started_at,omitempty"`
	FinishedAt    time.Time `json:"finished_at,omitempty"`
	Notes         []string  `json:"notes"`
}

func NewRun(campaign Campaign) Run {
	return Run{ID: NewID("run"), CampaignID: campaign.ID, InstrumentIDs: append([]string(nil), campaign.InstrumentIDs...), Phase: RunCreated, Notes: []string{}}
}
func (r *Run) Lease(id string) error {
	if r.Phase != RunCreated {
		return ErrConflict
	}
	r.LeaseID = id
	r.Phase = RunLeased
	r.StartedAt = time.Now().UTC()
	return nil
}
func (r *Run) BeginSampling() error {
	if r.Phase != RunLeased {
		return ErrConflict
	}
	r.Phase = RunSampling
	return nil
}
func (r *Run) BeginReview() error {
	if r.Phase != RunSampling {
		return ErrConflict
	}
	r.Phase = RunReviewing
	return nil
}
func (r *Run) Finish() error {
	if r.Phase != RunReviewing {
		return ErrConflict
	}
	r.Phase = RunFinished
	r.FinishedAt = time.Now().UTC()
	return nil
}
func (r *Run) Block(reason string) {
	r.Phase = RunBlocked
	r.Notes = append(r.Notes, reason)
	r.FinishedAt = time.Now().UTC()
}
func (r *Run) AddNote(note string) {
	if note != "" {
		r.Notes = append(r.Notes, note)
	}
}
func (r Run) AcceptsReadings() bool { return r.Phase == RunSampling || r.Phase == RunReviewing }
func (r Run) Terminal() bool        { return r.Phase == RunFinished || r.Phase == RunBlocked }
func (r Run) LeaseActive() bool     { return !r.Terminal() }
