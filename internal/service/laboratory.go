package service

import (
	"example.com/lab-calibration-ops/internal/catalog"
	"example.com/lab-calibration-ops/internal/domain"
	"example.com/lab-calibration-ops/internal/scheduler"
	"example.com/lab-calibration-ops/internal/telemetry"
)

type Laboratory struct {
	store      *catalog.Store
	dispatcher *scheduler.Dispatcher
	analyzer   *telemetry.Analyzer
	feed       *telemetry.Feed
	policy     domain.DispatchPolicy
}

func NewLaboratory() *Laboratory {
	policy := domain.DefaultDispatchPolicy()
	return &Laboratory{store: catalog.NewStore(), dispatcher: scheduler.NewDispatcher(policy), analyzer: telemetry.NewAnalyzer(0.12), feed: telemetry.NewFeed(), policy: policy}
}
func (l *Laboratory) Counts() map[string]int                { return l.store.SnapshotCounts() }
func (l *Laboratory) SchedulerSnapshot() scheduler.Snapshot { return l.dispatcher.Snapshot() }
func (l *Laboratory) Policy() domain.DispatchPolicy         { return l.policy }
func (l *Laboratory) Seed()                                 { Seed(l) }
