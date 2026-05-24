package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	url := flag.String("url", "http://127.0.0.1:8205/api/profiles", "target URL")
	requests := flag.Int("requests", 10000, "total requests")
	concurrency := flag.Int("concurrency", 1, "parallel workers")
	flag.Parse()

	if *requests < 1 || *concurrency < 1 {
		fmt.Fprintln(os.Stderr, "requests and concurrency must be positive")
		os.Exit(2)
	}

	transport := &http.Transport{
		MaxIdleConns:        *concurrency,
		MaxIdleConnsPerHost: *concurrency,
		MaxConnsPerHost:     *concurrency,
	}
	client := &http.Client{Transport: transport, Timeout: 10 * time.Second}

	jobs := make(chan struct{})
	latencies := make([]time.Duration, 0, *requests)
	var mu sync.Mutex
	var failed int64
	var workers sync.WaitGroup

	start := time.Now()
	for range *concurrency {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for range jobs {
				requestStart := time.Now()
				response, err := client.Get(*url)
				elapsed := time.Since(requestStart)
				if err != nil {
					atomic.AddInt64(&failed, 1)
					continue
				}
				_, _ = io.Copy(io.Discard, response.Body)
				_ = response.Body.Close()
				if response.StatusCode >= http.StatusBadRequest {
					atomic.AddInt64(&failed, 1)
					continue
				}
				mu.Lock()
				latencies = append(latencies, elapsed)
				mu.Unlock()
			}
		}()
	}
	for range *requests {
		jobs <- struct{}{}
	}
	close(jobs)
	workers.Wait()
	duration := time.Since(start)

	if len(latencies) == 0 {
		fmt.Fprintln(os.Stderr, "no successful requests")
		os.Exit(1)
	}
	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })

	var sum time.Duration
	for _, latency := range latencies {
		sum += latency
	}
	rps := float64(len(latencies)) / duration.Seconds()

	fmt.Printf("| `%s` | %d | %.0f | %.3f | %.3f | %.3f | %d |\n",
		*url, *concurrency, rps,
		milliseconds(sum/time.Duration(len(latencies))),
		milliseconds(percentile(latencies, 95)),
		milliseconds(percentile(latencies, 99)),
		failed,
	)
}

func percentile(values []time.Duration, percent int) time.Duration {
	index := (len(values)*percent + 99) / 100
	if index < 1 {
		index = 1
	}
	return values[index-1]
}

func milliseconds(duration time.Duration) float64 {
	return float64(duration.Microseconds()) / 1000
}
