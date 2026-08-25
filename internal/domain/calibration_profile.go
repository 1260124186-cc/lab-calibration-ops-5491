package domain

import (
	"math"
	"sort"
	"strings"
	"time"
)

type CalibrationPoint struct {
	Label    string  `json:"label"`
	Expected float64 `json:"expected"`
	Observed float64 `json:"observed"`
	Weight   float64 `json:"weight"`
}

type CalibrationProfile struct {
	ID           string             `json:"id"`
	InstrumentID string             `json:"instrument_id"`
	Metric       string             `json:"metric"`
	Tolerance    float64            `json:"tolerance"`
	Points       []CalibrationPoint `json:"points"`
	CreatedAt    time.Time          `json:"created_at"`
	UpdatedAt    time.Time          `json:"updated_at"`
}

func NewCalibrationProfile(instrumentID, metric string, tolerance float64) (CalibrationProfile, error) {
	if strings.TrimSpace(instrumentID) == "" {
		return CalibrationProfile{}, Invalid("instrument_id", "is required")
	}
	cleanMetric, err := RequireText("metric", metric, 80)
	if err != nil {
		return CalibrationProfile{}, err
	}
	if tolerance <= 0 || tolerance > 1 {
		return CalibrationProfile{}, Invalid("tolerance", "must be in (0,1]")
	}
	now := time.Now().UTC()
	return CalibrationProfile{ID: NewID("profile"), InstrumentID: instrumentID, Metric: cleanMetric, Tolerance: tolerance, Points: []CalibrationPoint{}, CreatedAt: now, UpdatedAt: now}, nil
}

func (p *CalibrationProfile) AddPoint(point CalibrationPoint) error {
	label, err := RequireText("label", point.Label, 60)
	if err != nil {
		return err
	}
	if math.IsNaN(point.Expected) || math.IsNaN(point.Observed) {
		return Invalid("point", "values must be finite")
	}
	if point.Weight <= 0 || point.Weight > 10 {
		return Invalid("weight", "must be between 0 and 10")
	}
	point.Label = label
	for index := range p.Points {
		if p.Points[index].Label == point.Label {
			p.Points[index] = point
			p.UpdatedAt = time.Now().UTC()
			return nil
		}
	}
	p.Points = append(p.Points, point)
	sort.Slice(p.Points, func(i, j int) bool { return p.Points[i].Expected < p.Points[j].Expected })
	p.UpdatedAt = time.Now().UTC()
	return nil
}

func (p CalibrationProfile) Point(label string) (CalibrationPoint, error) {
	for _, point := range p.Points {
		if point.Label == label {
			return point, nil
		}
	}
	return CalibrationPoint{}, ErrNotFound
}

func (p CalibrationProfile) ErrorRatio(point CalibrationPoint) float64 {
	if point.Expected == 0 {
		return math.Abs(point.Observed)
	}
	return math.Abs(point.Observed-point.Expected) / math.Abs(point.Expected)
}

func (p CalibrationProfile) WeightedError() float64 {
	if len(p.Points) == 0 {
		return 0
	}
	weighted, weights := 0.0, 0.0
	for _, point := range p.Points {
		weighted += p.ErrorRatio(point) * point.Weight
		weights += point.Weight
	}
	if weights == 0 {
		return 0
	}
	return weighted / weights
}

func (p CalibrationProfile) WithinTolerance() bool {
	return p.WeightedError() <= p.Tolerance
}

func (p CalibrationProfile) RequiredSamples() int {
	if len(p.Points) < 3 {
		return 3
	}
	return len(p.Points)
}

func (p CalibrationProfile) Stable() bool {
	if len(p.Points) < p.RequiredSamples() {
		return false
	}
	return p.WithinTolerance()
}

func (p CalibrationProfile) Labels() []string {
	labels := make([]string, 0, len(p.Points))
	for _, point := range p.Points {
		labels = append(labels, point.Label)
	}
	return labels
}

func (p *CalibrationProfile) RemovePoint(label string) error {
	for index, point := range p.Points {
		if point.Label == label {
			p.Points = append(p.Points[:index], p.Points[index+1:]...)
			p.UpdatedAt = time.Now().UTC()
			return nil
		}
	}
	return ErrNotFound
}

func (p CalibrationProfile) Summary() map[string]any {
	return map[string]any{
		"profile_id":       p.ID,
		"instrument_id":    p.InstrumentID,
		"metric":           p.Metric,
		"points":           len(p.Points),
		"weighted_error":   p.WeightedError(),
		"within_tolerance": p.WithinTolerance(),
	}
}
