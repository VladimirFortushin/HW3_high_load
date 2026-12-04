package analytics

import (
	"testing"
	"time"
)

func TestRollingAverage(t *testing.T) {
	analyzer := NewAnalyzer(3)

	values := []float64{10, 20, 30, 40}

	var result Analysis

	for _, value := range values {
		result = analyzer.Process(MetricEvent{
			Timestamp: time.Now(),
			CPU:       value,
			RPS:       100,
		})
	}

	expected := 30.0

	if result.CPUAverage != expected {
		t.Errorf(
			"expected average %.2f, got %.2f",
			expected,
			result.CPUAverage,
		)
	}
}

func TestAnomalyDetection(t *testing.T) {
	analyzer := NewAnalyzer(50)

	for i := 0; i < 20; i++ {
		analyzer.Process(MetricEvent{
			Timestamp: time.Now(),
			CPU:       10,
			RPS:       100,
		})
	}

	result := analyzer.Process(MetricEvent{
		Timestamp: time.Now(),
		CPU:       95,
		RPS:       100,
	})

	if !result.IsAnomaly {
		t.Error("expected anomaly to be detected")
	}

	if result.CPUZScore <= 2 {
		t.Errorf(
			"expected CPU Z-score > 2, got %.2f",
			result.CPUZScore,
		)
	}
}

func TestNoAnomaly(t *testing.T) {
	analyzer := NewAnalyzer(50)

	for i := 0; i < 20; i++ {
		result := analyzer.Process(MetricEvent{
			Timestamp: time.Now(),
			CPU:       10,
			RPS:       100,
		})

		if result.IsAnomaly {
			t.Error("unexpected anomaly")
		}
	}
}
