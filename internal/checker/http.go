package checker

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"urlwatch/internal/domain"
)

type HTTPChecker struct {
	Client *http.Client
}

func NewHTTPChecker() HTTPChecker {
	return HTTPChecker{Client: &http.Client{}}
}

func (c HTTPChecker) Check(ctx context.Context, rawURL string) domain.CheckResult {
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return failed(rawURL, start, err)
	}

	client := c.Client
	if client == nil {
		client = http.DefaultClient
	}

	resp, err := client.Do(req)
	if err != nil {
		return failed(rawURL, start, err)
	}
	defer resp.Body.Close()

	return domain.CheckResult{
		URL:        rawURL,
		StatusCode: resp.StatusCode,
		OK:         resp.StatusCode >= 200 && resp.StatusCode < 400,
		LatencyMS:  time.Since(start).Milliseconds(),
	}
}

func failed(rawURL string, start time.Time, err error) domain.CheckResult {
	return domain.CheckResult{
		URL:       rawURL,
		OK:        false,
		LatencyMS: time.Since(start).Milliseconds(),
		Error:     fmt.Sprint(err),
	}
}
