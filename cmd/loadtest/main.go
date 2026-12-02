package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"sort"
	"sync"
	"time"
)

func main() {
	baseURL := flag.String("url", "http://localhost:8080", "service base URL")
	total := flag.Int("n", 200, "total requests")
	concurrency := flag.Int("c", 20, "concurrent workers")
	flag.Parse()
	if *total < 1 || *concurrency < 1 {
		panic("n and c must be positive")
	}
	latencies := make([]time.Duration, 0, *total)
	var mu sync.Mutex
	var wg sync.WaitGroup
	var errors int
	jobs := make(chan int)
	client := &http.Client{Timeout: 30 * time.Second}
	started := time.Now()
	for worker := 0; worker < *concurrency; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for index := range jobs {
				latency, err := call(client, *baseURL, index)
				mu.Lock()
				if err != nil {
					errors++
				} else {
					latencies = append(latencies, latency)
				}
				mu.Unlock()
			}
		}()
	}
	for i := 0; i < *total; i++ {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	elapsed := time.Since(started)
	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
	fmt.Printf("requests=%d concurrency=%d qps=%.2f p50=%s p95=%s errors=%d\n", *total, *concurrency, float64(*total)/elapsed.Seconds(), percentile(latencies, 0.50), percentile(latencies, 0.95), errors)
}

func call(client *http.Client, baseURL string, index int) (time.Duration, error) {
	payload, _ := json.Marshal(map[string]any{"query": "streaming async generation", "sessionId": fmt.Sprintf("load-%d", index)})
	started := time.Now()
	resp, err := client.Post(baseURL+"/v1/app/chat/stream", "application/json", bytes.NewReader(payload))
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	_, readErr := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("status %d", resp.StatusCode)
	}
	return time.Since(started), readErr
}

func percentile(values []time.Duration, p float64) time.Duration {
	if len(values) == 0 {
		return 0
	}
	index := int(float64(len(values)-1) * p)
	return values[index]
}
