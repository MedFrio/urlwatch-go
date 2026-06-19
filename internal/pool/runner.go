package pool

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"urlwatch/internal/domain"
)

type Runner struct {
	Checker domain.Checker
	Now     func() time.Time
	NewID   func() string
}

type job struct {
	Index int
	URL   string
}

type checked struct {
	Index  int
	Result domain.CheckResult
}

var idCounter atomic.Uint64

func (r Runner) Run(ctx context.Context, urls []string, options domain.Options) (domain.Batch, error) {
	if r.Checker == nil {
		return domain.Batch{}, domain.ValidationError{Field: "checker", Message: "is required"}
	}

	options = domain.NormalizeOptions(options)
	if err := domain.ValidateOptions(options); err != nil {
		return domain.Batch{}, err
	}
	if err := domain.ValidateURLs(urls); err != nil {
		return domain.Batch{}, err
	}

	now := r.Now
	if now == nil {
		now = time.Now
	}
	newID := r.NewID
	if newID == nil {
		newID = defaultID
	}

	start := now()
	jobs := make(chan job)
	results := make(chan checked, len(urls))
	workerCount := min(options.Concurrency, len(urls))

	var wg sync.WaitGroup
	wg.Add(workerCount)
	for workerID := 0; workerID < workerCount; workerID++ {
		go r.worker(ctx, options, jobs, results, &wg)
	}

	go func() {
		defer close(jobs)
		for index, rawURL := range urls {
			select {
			case <-ctx.Done():
				return
			case jobs <- job{Index: index, URL: rawURL}:
			}
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	orderedResults := make([]domain.CheckResult, len(urls))
	received := 0
	for result := range results {
		orderedResults[result.Index] = result.Result
		received++
	}

	for index, result := range orderedResults {
		if result.URL == "" {
			message := "not processed"
			if ctx.Err() != nil {
				message = ctx.Err().Error()
			}
			orderedResults[index] = domain.CheckResult{
				URL:   urls[index],
				OK:    false,
				Error: message,
			}
		}
	}

	if received == 0 && ctx.Err() != nil {
		return domain.Batch{}, fmt.Errorf("run batch: %w", ctx.Err())
	}

	duration := now().Sub(start)
	return domain.Batch{
		ID:        newID(),
		CreatedAt: start.UTC(),
		Summary:   domain.Summarize(orderedResults, duration),
		Results:   orderedResults,
	}, nil
}

func (r Runner) worker(ctx context.Context, options domain.Options, jobs <-chan job, results chan<- checked, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case current, ok := <-jobs:
			if !ok {
				return
			}
			urlCtx, cancel := context.WithTimeout(ctx, time.Duration(options.TimeoutMS)*time.Millisecond)
			result := r.Checker.Check(urlCtx, current.URL)
			cancel()

			select {
			case <-ctx.Done():
				return
			case results <- checked{Index: current.Index, Result: result}:
			}
		}
	}
}

func defaultID() string {
	return fmt.Sprintf("b_%06x", idCounter.Add(1))
}

func min(a int, b int) int {
	if a < b {
		return a
	}
	return b
}
