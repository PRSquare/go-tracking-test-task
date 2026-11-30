package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"time"
)

var (
	ErrProviderUnitNotFound    = errors.New("not found")
	ErrProviderTooManyRequests = errors.New("too many requests")
	ErrProviderUnknownError    = errors.New("unknown provider error")
	ErrProviderInvalidResponse = errors.New("invalid response from a provider")
	ErrProviderRequestCanceled = errors.New("request canceled")
	ErrProviderInvalidUrl      = errors.New("invalid url")
)

type (
	ExternalProviderService struct {
		Url           string
		client        *http.Client
		throttler     <-chan time.Time
		totalRequests int
	}
)

func NewExternalProviderService(urlStr string, rateLimit time.Duration) *ExternalProviderService {
	urlObj, err := url.ParseRequestURI(urlStr)
	if err != nil {
		log.Panic(err)
	}

	return &ExternalProviderService{
		Url:           urlObj.String(),
		client:        http.DefaultClient,
		throttler:     time.Tick(rateLimit),
		totalRequests: 0,
	}
}

func (s *ExternalProviderService) RequestData(ctx context.Context, unitId string) (ProviderResponse, error) {
	select {
	case <-ctx.Done():
		log.Println("request context was closed before the request was started. This might be caused by high rate limit.")
		return ProviderResponse{}, ErrProviderRequestCanceled
	case <-s.throttler:
	}

	fullUrl, err := url.JoinPath(s.Url, unitId)
	if err != nil {
		return ProviderResponse{}, err
	}
	
	s.totalRequests++
	req, err := http.NewRequestWithContext(ctx, "GET", fullUrl, nil)
	if err != nil {
		return ProviderResponse{}, err
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return ProviderResponse{}, err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case 200:
		var data ProviderResponse
		if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
			log.Println(err)
			return ProviderResponse{}, ErrProviderInvalidResponse
		}
		return data, nil
	case 404:
		return ProviderResponse{}, ErrProviderUnitNotFound
	case 429:
		return ProviderResponse{}, ErrProviderTooManyRequests // TODO: add delay
	default:
		log.Printf("unit data request failed with: %s\n", resp.Status)
		return ProviderResponse{}, ErrProviderUnknownError
	}

}

func (s *ExternalProviderService) SetUrl(urlStr string) (string, error) {
	urlObj, err := url.ParseRequestURI(urlStr)
	if err != nil {
		return s.Url, ErrProviderInvalidUrl
	}
	s.Url = urlObj.String()
	return s.Url, nil
}

func (s *ExternalProviderService) TotalRequests() int {
	return s.totalRequests
}
