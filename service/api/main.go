package main

import (
	"encoding/json"
	"time"
)

type (
	Timestamp int64

	ProvideSourceRequest struct {
		Url string `json:"url"`
	}

	ImportRequest struct {
		TakenAt Timestamp          `json:"taken_at"`
		Units   []*json.RawMessage `json:"units"` // the unit is not guaranteed to match provider response
	}

	ImportResponse struct {
		Imported int32 `json:"imported"`
		Skipped  int32 `json:"skipped"`
		Dropped  int32 `json:"dropped"`
	}

	SummaryResponse struct {
		Param string  `json:"param"`
		Fleet string  `json:"fleet"`
		Units int32   `json:"units"`
		Min   float64 `json:"min"`
		Max   float64 `json:"max"`
		Avg   float64 `json:"avg"`
	}

	StatsResponse struct {
		ServedLocal        int `json:"served_local"`
		ServedFromProvider int `json:"served_from_provider"`
		ProviderReads      int `json:"provider_reads"`
		Units              int `json:"units"`
	}

	// ProviderResponse is the response from a provider when everything actually works
	ProviderResponse struct {
		Unit   string         `json:"unit"`
		Fleet  string         `json:"fleet"`
		Ts     Timestamp      `json:"timestamp"`
		Params map[string]any `json:"params"`
	}
)

func main() {
	cacheService := NewCacheService()
	externalProviderService := NewExternalProviderService("http://localhost:3001/units", time.Second/20)
	service := NewMainService(cacheService, externalProviderService)
	handler := NewRequestHandler(service)
	ServeHttp(handler, 3000)

}
