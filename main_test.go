package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

func TestWeatherCacheAndOfflineFallback(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		fmt.Fprint(w, `{"current_weather":{"temperature":30.5,"windspeed":12.3}}`)
	}))
	defer srv.Close()

	cachePath := filepath.Join(t.TempDir(), "cache.json")
	wc := &WeatherClient{
		BaseURL:   srv.URL,
		CacheFile: cachePath,
		TTL:       10 * time.Minute,
		HTTP:      &http.Client{Timeout: 2 * time.Second},
	}

	// Panggilan pertama -> live
	d1, err := wc.Fetch("Jakarta", -6.2, 106.8)
	if err != nil || d1.FromCache || d1.Temperature != 30.5 {
		t.Fatalf("unexpected first fetch: %+v, err=%v", d1, err)
	}

	// Panggilan kedua -> dari cache
	d2, err := wc.Fetch("Jakarta", -6.2, 106.8)
	if err != nil || !d2.FromCache || calls != 1 {
		t.Fatalf("expected cache hit with calls=1, got %+v calls=%d err=%v", d2, calls, err)
	}

	// Simulasi offline saat TTL habis -> fallback ke cache
	wc.TTL = 0
	wc.BaseURL = "http://127.0.0.1:1"
	d3, err := wc.Fetch("Jakarta", -6.2, 106.8)
	if err != nil || !d3.FromCache || d3.Temperature != 30.5 {
		t.Fatalf("expected offline cache fallback, got %+v err=%v", d3, err)
	}
}
