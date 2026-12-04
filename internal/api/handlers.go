package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"stream-analytics/internal/analytics"
	"stream-analytics/internal/cache"
	"stream-analytics/internal/processor"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type API struct {
	processor *processor.Processor
	cache     *cache.RedisCache

	registry       *prometheus.Registry
	requestsTotal  *prometheus.CounterVec
	eventsTotal    prometheus.Counter
	acceptedTotal  prometheus.Counter
	rejectedTotal  prometheus.Counter
	anomaliesTotal prometheus.Counter
	latency        prometheus.Histogram

	mu     sync.RWMutex
	latest []analytics.Analysis
}

func NewAPI(p *processor.Processor, redisCache *cache.RedisCache) *API {
	registry := prometheus.NewRegistry()

	requestsTotal := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests.",
		},
		[]string{"method", "path", "status"},
	)

	eventsTotal := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "events_received_total",
		Help: "Total number of valid received events.",
	})

	acceptedTotal := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "events_accepted_total",
		Help: "Total number of accepted events.",
	})

	rejectedTotal := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "events_rejected_total",
		Help: "Total number of rejected events.",
	})

	anomaliesTotal := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "anomalies_detected_total",
		Help: "Total number of detected anomalies.",
	})

	latency := prometheus.NewHistogram(prometheus.HistogramOpts{
		Name:    "http_request_duration_seconds",
		Help:    "HTTP request duration in seconds.",
		Buckets: prometheus.DefBuckets,
	})

	registry.MustRegister(
		requestsTotal,
		eventsTotal,
		acceptedTotal,
		rejectedTotal,
		anomaliesTotal,
		latency,
	)

	return &API{
		processor:      p,
		cache:          redisCache,
		registry:       registry,
		requestsTotal:  requestsTotal,
		eventsTotal:    eventsTotal,
		acceptedTotal:  acceptedTotal,
		rejectedTotal:  rejectedTotal,
		anomaliesTotal: anomaliesTotal,
		latency:        latency,
		latest:         make([]analytics.Analysis, 0, 100),
	}
}

func (a *API) CollectResults(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return

		case result, ok := <-a.processor.Results():
			if !ok {
				return
			}

			a.mu.Lock()
			a.latest = append(a.latest, result)
			if len(a.latest) > 100 {
				a.latest = a.latest[len(a.latest)-100:]
			}
			a.mu.Unlock()

			if result.IsAnomaly {
				a.anomaliesTotal.Inc()
			}

			if err := a.cache.SaveAnalysis(ctx, result); err != nil {
				continue
			}
		}
	}
}

func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /metrics", a.handleMetrics)
	mux.HandleFunc("GET /analyze", a.handleAnalyze)
	mux.Handle(
		"GET /metrics/prometheus",
		promhttp.HandlerFor(a.registry, promhttp.HandlerOpts{}),
	)

	return a.instrument(mux)
}

func (a *API) handleMetrics(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var event analytics.MetricEvent

	if err := decoder.Decode(&event); err != nil {
		http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
		a.rejectedTotal.Inc()
		return
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		http.Error(w, "request must contain one JSON object", http.StatusBadRequest)
		a.rejectedTotal.Inc()
		return
	}

	if event.Timestamp.IsZero() ||
		math.IsNaN(event.CPU) ||
		math.IsInf(event.CPU, 0) ||
		event.CPU < 0 ||
		event.CPU > 100 ||
		math.IsNaN(event.RPS) ||
		math.IsInf(event.RPS, 0) ||
		event.RPS < 0 {
		http.Error(w, "invalid metric values", http.StatusBadRequest)
		a.rejectedTotal.Inc()
		return
	}

	a.eventsTotal.Inc()

	if err := a.processor.Submit(r.Context(), event); err != nil {
		a.rejectedTotal.Inc()
		http.Error(w, "processing queue is full", http.StatusServiceUnavailable)
		return
	}

	a.acceptedTotal.Inc()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"status": "accepted",
	})
}

func (a *API) handleAnalyze(w http.ResponseWriter, r *http.Request) {
	results, err := a.cache.GetLatest(r.Context(), 100)

	if err != nil {
		a.mu.RLock()
		results = append([]analytics.Analysis(nil), a.latest...)
		a.mu.RUnlock()
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"count":   len(results),
		"results": results,
	})
}

func (a *API) instrument(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		recorder := &statusRecorder{
			ResponseWriter: w,
			status:         http.StatusOK,
		}

		next.ServeHTTP(recorder, r)

		a.requestsTotal.WithLabelValues(
			r.Method,
			r.URL.Path,
			strconv.Itoa(recorder.status),
		).Inc()

		a.latency.Observe(time.Since(start).Seconds())
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}
