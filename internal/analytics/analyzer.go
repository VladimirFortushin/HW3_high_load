package analytics

import (
	"math"
	"sync"
	"time"
)

type MetricEvent struct {
	Timestamp time.Time `json:"timestamp"`
	CPU       float64   `json:"cpu"`
	RPS       float64   `json:"rps"`
}

type Analysis struct {
	Timestamp time.Time `json:"timestamp"`

	CPU float64 `json:"cpu"`
	RPS float64 `json:"rps"`

	CPUAverage float64 `json:"cpu_average"`
	RPSAverage float64 `json:"rps_average"`

	CPUZScore float64 `json:"cpu_z_score"`
	RPSZScore float64 `json:"rps_z_score"`

	IsAnomaly bool `json:"is_anomaly"`
}

type Analyzer struct {
	mu sync.Mutex

	window     int
	minSamples int

	cpuValues []float64
	rpsValues []float64
}

func NewAnalyzer(window int) *Analyzer {
	if window <= 0 {
		window = 50
	}

	return &Analyzer{
		window:     window,
		minSamples: 10,
		cpuValues:  make([]float64, 0, window),
		rpsValues:  make([]float64, 0, window),
	}
}

func (a *Analyzer) Process(event MetricEvent) Analysis {
	a.mu.Lock()
	defer a.mu.Unlock()

	cpuZ := calculateZScore(event.CPU, a.cpuValues)
	rpsZ := calculateZScore(event.RPS, a.rpsValues)

	isAnomaly := false

	if len(a.cpuValues) >= a.minSamples &&
		math.Abs(cpuZ) > 2 {
		isAnomaly = true
	}

	if len(a.rpsValues) >= a.minSamples &&
		math.Abs(rpsZ) > 2 {
		isAnomaly = true
	}

	a.cpuValues = appendWindow(
		a.cpuValues,
		event.CPU,
		a.window,
	)

	a.rpsValues = appendWindow(
		a.rpsValues,
		event.RPS,
		a.window,
	)

	return Analysis{
		Timestamp:  event.Timestamp,
		CPU:        event.CPU,
		RPS:        event.RPS,
		CPUAverage: calculateAverage(a.cpuValues),
		RPSAverage: calculateAverage(a.rpsValues),
		CPUZScore:  cpuZ,
		RPSZScore:  rpsZ,
		IsAnomaly:  isAnomaly,
	}
}

func calculateZScore(value float64, values []float64) float64 {
	if len(values) < 2 {
		return 0
	}

	mean := calculateAverage(values)

	variance := 0.0

	for _, v := range values {
		diff := v - mean
		variance += diff * diff
	}

	variance /= float64(len(values))

	stdDev := math.Sqrt(variance)

	if stdDev == 0 {
		if value == mean {
			return 0
		}

		return math.Copysign(3, value-mean)
	}

	return (value - mean) / stdDev
}

func calculateAverage(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}

	sum := 0.0

	for _, value := range values {
		sum += value
	}

	return sum / float64(len(values))
}

func appendWindow(
	values []float64,
	value float64,
	window int,
) []float64 {
	values = append(values, value)

	if len(values) > window {
		values = values[len(values)-window:]
	}

	return values
}
