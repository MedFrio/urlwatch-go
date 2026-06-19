package domain

import (
	"errors"
	"testing"
	"time"
)

func TestValidateOptions(t *testing.T) {
	tests := []struct {
		name    string
		options Options
		wantErr bool
	}{
		{name: "valid", options: Options{Concurrency: 4, TimeoutMS: 2000}},
		{name: "low concurrency", options: Options{Concurrency: 0, TimeoutMS: 2000}, wantErr: true},
		{name: "high concurrency", options: Options{Concurrency: 51, TimeoutMS: 2000}, wantErr: true},
		{name: "low timeout", options: Options{Concurrency: 4, TimeoutMS: 99}, wantErr: true},
		{name: "high timeout", options: Options{Concurrency: 4, TimeoutMS: 30001}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateOptions(tt.options)
			if tt.wantErr && err == nil {
				t.Fatal("expected error")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if err != nil {
				var validation ValidationError
				if !errors.As(err, &validation) {
					t.Fatalf("expected ValidationError, got %T", err)
				}
			}
		})
	}
}

func TestValidateURLs(t *testing.T) {
	tests := []struct {
		name    string
		urls    []string
		wantErr bool
	}{
		{name: "valid", urls: []string{"https://go.dev", "http://example.com"}},
		{name: "empty", urls: nil, wantErr: true},
		{name: "bad scheme", urls: []string{"ftp://example.com"}, wantErr: true},
		{name: "relative", urls: []string{"/relative"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateURLs(tt.urls)
			if tt.wantErr && err == nil {
				t.Fatal("expected error")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestSummarize(t *testing.T) {
	results := []CheckResult{
		{URL: "https://up.example", OK: true},
		{URL: "https://down.example", OK: false},
		{URL: "https://also-up.example", OK: true},
	}

	got := Summarize(results, 1234*time.Millisecond)
	if got.Total != 3 || got.Up != 2 || got.Down != 1 || got.DurationMS != 1234 {
		t.Fatalf("unexpected summary: %+v", got)
	}
}
