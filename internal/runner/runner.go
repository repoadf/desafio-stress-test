package runner

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/repoadf/desafio-stress-test/internal/config"
)

type Result struct {
	TotalRequests int
	TotalTime     time.Duration
	StatusCounts  map[int]int
}

func Run(ctx context.Context, cfg config.Config) Result {
	start := time.Now()

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	jobs := make(chan struct{}, cfg.Requests)
	results := make(chan int, cfg.Requests)

	var wg sync.WaitGroup

	for i := 0; i < cfg.Concurrency; i++ {
		wg.Add(1)
		go worker(ctx, client, cfg.URL.String(), jobs, results, &wg)
	}

	for i := 0; i < cfg.Requests; i++ {
		jobs <- struct{}{}
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()

	statusCounts := make(map[int]int)
	for code := range results {
		statusCounts[code]++
	}

	return Result{
		TotalRequests: cfg.Requests,
		TotalTime:     time.Since(start),
		StatusCounts:  statusCounts,
	}
}

func worker(ctx context.Context, client *http.Client, url string, jobs <-chan struct{}, results chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()

	for range jobs {
		select {
		case <-ctx.Done():
			results <- 0
			continue
		default:
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			results <- 0
			continue
		}

		resp, err := client.Do(req)
		if err != nil {
			results <- 0
			continue
		}
		resp.Body.Close()
		results <- resp.StatusCode
	}
}
