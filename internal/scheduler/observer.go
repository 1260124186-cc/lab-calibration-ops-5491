package scheduler

import "example.com/lab-calibration-ops/internal/domain"

type Snapshot struct {
	Active     int `json:"active"`
	Pending    int `json:"pending"`
	EventCount int `json:"event_count"`
}

func (d *Dispatcher) Snapshot() Snapshot {
	events := d.Events()
	return Snapshot{Active: d.Active(), Pending: d.Pending(), EventCount: len(events)}
}
func (d *Dispatcher) CanStart(policy domain.DispatchPolicy) bool { return policy.CanLease(d.Active()) }
func (d *Dispatcher) IsLeased(run domain.Run) bool               { return run.LeaseActive() && d.leases.Has(run.ID) }
func (d *Dispatcher) Forget(runID string)                        { d.queue.Remove(runID) }
func (d *Dispatcher) DrainEvents() []Event                       { events := d.Events(); return events }
