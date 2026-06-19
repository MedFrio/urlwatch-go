package domain

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"time"
)

const (
	DefaultConcurrency = 8
	MinConcurrency     = 1
	MaxConcurrency     = 50

	DefaultTimeoutMS = 5000
	MinTimeoutMS     = 100
	MaxTimeoutMS     = 30000

	MaxURLs = 100
)

var ErrBatchNotFound = errors.New("batch not found")

type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

type CheckResult struct {
	URL        string `json:"url"`
	StatusCode int    `json:"status_code,omitempty"`
	OK         bool   `json:"ok"`
	LatencyMS  int64  `json:"latency_ms"`
	Error      string `json:"error,omitempty"`
}

type Summary struct {
	Total      int   `json:"total"`
	Up         int   `json:"up"`
	Down       int   `json:"down"`
	DurationMS int64 `json:"duration_ms"`
}

type Batch struct {
	ID        string        `json:"batch_id"`
	CreatedAt time.Time     `json:"created_at"`
	Summary   Summary       `json:"summary"`
	Results   []CheckResult `json:"results"`
}

type Options struct {
	Concurrency int `json:"concurrency"`
	TimeoutMS   int `json:"timeout_ms"`
}

type Checker interface {
	Check(ctx context.Context, rawURL string) CheckResult
}

type Store interface {
	Save(ctx context.Context, b Batch) error
	Get(ctx context.Context, id string) (Batch, error)
}

func NormalizeOptions(options Options) Options {
	if options.Concurrency == 0 {
		options.Concurrency = DefaultConcurrency
	}
	if options.TimeoutMS == 0 {
		options.TimeoutMS = DefaultTimeoutMS
	}
	return options
}

func ValidateOptions(options Options) error {
	if options.Concurrency < MinConcurrency || options.Concurrency > MaxConcurrency {
		return ValidationError{Field: "options.concurrency", Message: "must be between 1 and 50"}
	}
	if options.TimeoutMS < MinTimeoutMS || options.TimeoutMS > MaxTimeoutMS {
		return ValidationError{Field: "options.timeout_ms", Message: "must be between 100 and 30000"}
	}
	return nil
}

func ValidateURLs(urls []string) error {
	if len(urls) == 0 {
		return ValidationError{Field: "urls", Message: "must contain at least one URL"}
	}
	if len(urls) > MaxURLs {
		return ValidationError{Field: "urls", Message: "must contain at most 100 URLs"}
	}
	for i, rawURL := range urls {
		parsed, err := url.ParseRequestURI(rawURL)
		if err != nil || parsed.Scheme == "" || parsed.Host == "" {
			return ValidationError{Field: fmt.Sprintf("urls[%d]", i), Message: "must be a valid absolute URL"}
		}
		if parsed.Scheme != "http" && parsed.Scheme != "https" {
			return ValidationError{Field: fmt.Sprintf("urls[%d]", i), Message: "scheme must be http or https"}
		}
	}
	return nil
}

func Summarize(results []CheckResult, duration time.Duration) Summary {
	summary := Summary{
		Total:      len(results),
		DurationMS: duration.Milliseconds(),
	}
	for _, result := range results {
		if result.OK {
			summary.Up++
		} else {
			summary.Down++
		}
	}
	return summary
}
