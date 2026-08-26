package scheduler

import (
	"example.com/lab-calibration-ops/internal/domain"
	"sort"
	"sync"
)

type Queue struct {
	mu      sync.Mutex
	entries []Entry
}
type Entry struct {
	CampaignID string
	RunID      string
	Priority   int
	Weight     int
}

func NewQueue() *Queue { return &Queue{entries: []Entry{}} }
func (q *Queue) Push(entry Entry) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.entries = append(q.entries, entry)
	sort.SliceStable(q.entries, func(i, j int) bool { return q.entries[i].Weight > q.entries[j].Weight })
}
func (q *Queue) Pop() (Entry, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.entries) == 0 {
		return Entry{}, false
	}
	entry := q.entries[0]
	q.entries = q.entries[1:]
	return entry, true
}
func (q *Queue) Len() int { q.mu.Lock(); defer q.mu.Unlock(); return len(q.entries) }
func (q *Queue) Remove(runID string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	filtered := q.entries[:0]
	for _, entry := range q.entries {
		if entry.RunID != runID {
			filtered = append(filtered, entry)
		}
	}
	q.entries = filtered
}
func EntryFor(campaign domain.Campaign, run domain.Run, policy domain.DispatchPolicy) Entry {
	return Entry{CampaignID: campaign.ID, RunID: run.ID, Priority: campaign.Priority, Weight: policy.QueueWeight(campaign)}
}
