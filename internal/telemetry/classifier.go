package telemetry

import "example.com/lab-calibration-ops/internal/domain"

type Trend string

const (
	TrendUnknown Trend = "unknown"
	TrendStable  Trend = "stable"
	TrendRising  Trend = "rising"
	TrendFalling Trend = "falling"
)

type Classification struct {
	Trend      Trend   `json:"trend"`
	Confidence float64 `json:"confidence"`
	Samples    int     `json:"samples"`
}

func Classify(readings []domain.Reading) Classification {
	if len(readings) < 3 {
		return Classification{Trend: TrendUnknown, Samples: len(readings)}
	}
	up, down := 0, 0
	for index := 1; index < len(readings); index++ {
		if readings[index].Value > readings[index-1].Value {
			up++
		}
		if readings[index].Value < readings[index-1].Value {
			down++
		}
	}
	total := len(readings) - 1
	classification := Classification{Samples: len(readings)}
	if up == down {
		classification.Trend = TrendStable
		classification.Confidence = 1 - float64(up)/float64(total)
		return classification
	}
	if up > down {
		classification.Trend = TrendRising
		classification.Confidence = float64(up) / float64(total)
		return classification
	}
	classification.Trend = TrendFalling
	classification.Confidence = float64(down) / float64(total)
	return classification
}
func (c Classification) Significant() bool { return c.Trend != TrendUnknown && c.Confidence >= 0.7 }
