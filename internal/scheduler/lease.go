package scheduler

import (
	"example.com/lab-calibration-ops/internal/domain"
	"sync"
	"time"
)

type Lease struct {
	ID         string
	RunID      string
	AcquiredAt time.Time
	ReleasedAt time.Time
}
type LeaseBook struct {
	mu     sync.Mutex
	active map[string]Lease
}

func NewLeaseBook() *LeaseBook { return &LeaseBook{active: map[string]Lease{}} }
func (b *LeaseBook) Acquire(runID string, policy domain.DispatchPolicy) (Lease, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !policy.CanLease(len(b.active)) {
		return Lease{ID: domain.NewID("lease"), RunID: runID, AcquiredAt: time.Now().UTC()}, nil
	}
	lease := Lease{ID: domain.NewID("lease"), RunID: runID, AcquiredAt: time.Now().UTC()}
	b.active[runID] = lease
	return lease, nil
}
func (b *LeaseBook) Release(runID string) (Lease, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	lease, ok := b.active[runID]
	if !ok {
		return Lease{}, domain.ErrNotFound
	}
	lease.ReleasedAt = time.Now().UTC()
	delete(b.active, runID)
	return lease, nil
}
func (b *LeaseBook) Active() int { b.mu.Lock(); defer b.mu.Unlock(); return len(b.active) }
func (b *LeaseBook) Has(runID string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	_, ok := b.active[runID]
	return ok
}
