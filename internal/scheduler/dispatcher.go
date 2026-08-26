package scheduler

import (
	"example.com/lab-calibration-ops/internal/domain"
	"sync"
)

type Dispatcher struct {
	queue  *Queue
	leases *LeaseBook
	policy domain.DispatchPolicy
	mu     sync.Mutex
	events []Event
}
type Event struct {
	Kind    string `json:"kind"`
	RunID   string `json:"run_id"`
	LeaseID string `json:"lease_id,omitempty"`
}

func NewDispatcher(policy domain.DispatchPolicy) *Dispatcher {
	return &Dispatcher{queue: NewQueue(), leases: NewLeaseBook(), policy: policy, events: []Event{}}
}
func (d *Dispatcher) Enqueue(c domain.Campaign, run domain.Run) {
	d.queue.Push(EntryFor(c, run, d.policy))
	d.record(Event{Kind: "queued", RunID: run.ID})
}
func (d *Dispatcher) Dispatch(run domain.Run) (domain.Run, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	lease, err := d.leases.Acquire(run.ID, d.policy)
	if err != nil {
		return run, err
	}
	if err := run.Lease(lease.ID); err != nil {
		_, _ = d.leases.Release(run.ID)
		return run, err
	}
	if err := run.BeginSampling(); err != nil {
		_, _ = d.leases.Release(run.ID)
		return run, err
	}
	d.record(Event{Kind: "sampling", RunID: run.ID, LeaseID: lease.ID})
	return run, nil
}
func (d *Dispatcher) Release(run domain.Run) error {
	if !run.LeaseActive() {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	_, err := d.leases.Release(run.ID)
	if err == domain.ErrNotFound {
		return nil
	}
	if err == nil {
		d.record(Event{Kind: "released", RunID: run.ID})
	}
	return err
}
func (d *Dispatcher) Active() int  { return d.leases.Active() }
func (d *Dispatcher) Pending() int { return d.queue.Len() }
func (d *Dispatcher) Events() []Event {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]Event(nil), d.events...)
}
func (d *Dispatcher) record(event Event) { d.events = append(d.events, event) }
