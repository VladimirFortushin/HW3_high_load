
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

const (
	targetURL  = "http://localhost:8080/metrics"
	targetRPS  = 1000
	duration   = 120 * time.Second
	workers    = 200
)

type Event struct {
	Timestamp string  `json:"timestamp"`
	CPU       float64 `json:"cpu"`
	RPS       float64 `json:"rps"`
}

func main() {
	client := &http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        workers,
			MaxIdleConnsPerHost: workers,
			MaxConnsPerHost:     workers,
			IdleConnTimeout:     90 * time.Second,
		},
	}

	var sent atomic.Int64
	var accepted atomic.Int64
	var failed atomic.Int64

	var mu sync.Mutex
	var latencies []time.Duration

	jobs := make(chan struct{}, workers*2)
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for range jobs {
				event := Event{
					Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
					CPU:       45.5,
					RPS:       1200,
				}

				body, err := json.Marshal(event)
				if err != nil {
					failed.Add(1)
					continue
				}

				start := time.Now()

				req, err := http.NewRequest(
					http.MethodPost,
					targetURL,
					bytes.NewReader(body),
				)
				if err != nil {
					failed.Add(1)
					continue
				}

				req.Header.Set("Content-Type", "application/json")

				resp, err := client.Do(req)
				elapsed := time.Since(start)

				if err != nil {
					failed.Add(1)
					continue
				}

				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()

				if resp.StatusCode == http.StatusAccepted {
					accepted.Add(1)
				} else {
					failed.Add(1)
				}

				mu.Lock()
				latencies = append(latencies, elapsed)
				mu.Unlock()
			}
		}()
	}

	ticker := time.NewTicker(time.Second / targetRPS)
	defer ticker.Stop()

	fmt.Printf("Starting load test: %d RPS for %s\n", targetRPS, duration)

	start := time.Now()
	deadline := start.Add(duration)

	for time.Now().Before(deadline) {
		<-ticker.C
		sent.Add(1)

		select {
		case jobs <- struct{}{}:
		default:
			failed.Add(1)
		}
	}

	close(jobs)
	wg.Wait()

	elapsed := time.Since(start)

	mu.Lock()
	sort.Slice(latencies, func(i, j int) bool {
		return latencies[i] < latencies[j]
	})

	var p95 time.Duration
	if len(latencies) > 0 {
		index := int(float64(len(latencies)-1) * 0.95)
		p95 = latencies[index]
	}
	mu.Unlock()

	fmt.Println("\n========== LOAD TEST RESULTS ==========")
	fmt.Printf("Duration:       %s\n", elapsed.Round(time.Millisecond))
	fmt.Printf("Scheduled:      %d\n", sent.Load())
	fmt.Printf("Accepted:       %d\n", accepted.Load())
	fmt.Printf("Failed:         %d\n", failed.Load())
	fmt.Printf("Actual RPS:     %.2f\n", float64(accepted.Load())/elapsed.Seconds())
	fmt.Printf("P95 latency:    %s\n", p95)
	fmt.Println("=======================================")
}
