package catalog

import (
	"sort"
	"time"
)

type TimelineEvent struct {
	ID        string    `json:"id"`
	RunID     string    `json:"run_id"`
	Kind      string    `json:"kind"`
	Detail    string    `json:"detail"`
	CreatedAt time.Time `json:"created_at"`
}
type Timeline struct{ byRun map[string][]TimelineEvent }

func NewTimeline() *Timeline { return &Timeline{byRun: map[string][]TimelineEvent{}} }
func (t *Timeline) Append(event TimelineEvent) {
	t.byRun[event.RunID] = append(t.byRun[event.RunID], event)
}
func (t *Timeline) Events(runID string) []TimelineEvent {
	values := append([]TimelineEvent(nil), t.byRun[runID]...)
	sort.SliceStable(values, func(i, j int) bool { return values[i].CreatedAt.Before(values[j].CreatedAt) })
	return values
}
func (t *Timeline) Last(runID string) (TimelineEvent, bool) {
	values := t.byRun[runID]
	if len(values) == 0 {
		return TimelineEvent{}, false
	}
	return values[len(values)-1], true
}
func (t *Timeline) Count(runID string) int { return len(t.byRun[runID]) }
func (t *Timeline) Clear(runID string)     { delete(t.byRun, runID) }
