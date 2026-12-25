package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"
)

// WeatherData menyimpan data cuaca yang dicache.
type WeatherData struct {
	City        string  `json:"city"`
	Temperature float64 `json:"temperature_c"`
	WindSpeed   float64 `json:"wind_kmh"`
	FetchedAt   string  `json:"fetched_at"`
	FromCache   bool    `json:"from_cache"`
}

type openMeteoResp struct {
	CurrentWeather struct {
		Temperature float64 `json:"temperature"`
		WindSpeed   float64 `json:"windspeed"`
	} `json:"current_weather"`
}

// WeatherClient mengambil data cuaca dari API publik tanpa key (Open-Meteo) dengan cache & fallback offline.
type WeatherClient struct {
	BaseURL   string
	CacheFile string
	TTL       time.Duration
	HTTP      *http.Client
}

func (wc *WeatherClient) loadCache() (*WeatherData, bool) {
	raw, err := os.ReadFile(wc.CacheFile)
	if err != nil {
		return nil, false
	}
	var cached WeatherData
	if err := json.Unmarshal(raw, &cached); err != nil {
		return nil, false
	}
	cached.FromCache = true
	t, err := time.Parse(time.RFC3339, cached.FetchedAt)
	fresh := err == nil && time.Since(t) <= wc.TTL
	return &cached, fresh
}

func (wc *WeatherClient) saveCache(data *WeatherData) {
	toSave := *data
	toSave.FromCache = false
	raw, err := json.MarshalIndent(toSave, "", "  ")
	if err == nil {
		_ = os.WriteFile(wc.CacheFile, raw, 0644)
	}
}

func (wc *WeatherClient) Fetch(city string, lat, lon float64) (*WeatherData, error) {
	cached, fresh := wc.loadCache()
	if cached != nil && fresh && cached.City == city {
		return cached, nil
	}

	url := fmt.Sprintf("%s?latitude=%.4f&longitude=%.4f&current_weather=true", wc.BaseURL, lat, lon)
	resp, err := wc.HTTP.Get(url)
	if err != nil {
		if cached != nil {
			return cached, nil // fallback offline ke cache terakhir
		}
		return nil, fmt.Errorf("mode offline dan cache belum tersedia: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		if cached != nil {
			return cached, nil
		}
		return nil, fmt.Errorf("API mengembalikan status %d", resp.StatusCode)
	}

	var parsed openMeteoResp
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		if cached != nil {
			return cached, nil
		}
		return nil, err
	}

	data := &WeatherData{
		City:        city,
		Temperature: parsed.CurrentWeather.Temperature,
		WindSpeed:   parsed.CurrentWeather.WindSpeed,
		FetchedAt:   time.Now().UTC().Format(time.RFC3339),
		FromCache:   false,
	}
	wc.saveCache(data)
	return data, nil
}

func main() {
	city := flag.String("city", "Jakarta", "Nama kota")
	lat := flag.Float64("lat", -6.2088, "Latitude")
	lon := flag.Float64("lon", 106.8456, "Longitude")
	cacheFile := flag.String("cache", "weather_cache.json", "Path file cache")
	flag.Parse()

	client := &WeatherClient{
		BaseURL:   "https://api.open-meteo.com/v1/forecast",
		CacheFile: *cacheFile,
		TTL:       15 * time.Minute,
		HTTP:      &http.Client{Timeout: 5 * time.Second},
	}
	data, err := client.Fetch(*city, *lat, *lon)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	source := "live"
	if data.FromCache {
		source = "cache/offline"
	}
	fmt.Printf("Cuaca %s (%s)\n  Suhu  : %.1f C\n  Angin : %.1f km/j\n  Waktu : %s\n",
		data.City, source, data.Temperature, data.WindSpeed, data.FetchedAt)
}
