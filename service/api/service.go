package main

import "errors"
import "context"
import "log"
import "encoding/json"

const (
	SourceNotFound = "NOT_FOUND"
	SourceLocal    = "LOCAL"
	SourceProvider = "PROVIDER"
)

var (
	ErrServiceUnitNotFound = errors.New("data not found")
	ErrServiceTooManyRequests = errors.New("too many requests")
	ErrServiceCacheFailure = errors.New("cache record failed")
)

type (
	SourceType string

	MainService struct {
		cacheService       *CacheService
		externalProvider   *ExternalProviderService
		servedLocal        int
		servedFromProvider int
	}

	UnitData struct {
		Data         ProviderResponse
		ReceivedFrom SourceType
	}
)

func NewMainService(
	cacheService *CacheService,
	externalProvider *ExternalProviderService,
) *MainService {
	return &MainService{
		cacheService:       cacheService,
		externalProvider:   externalProvider,
		servedLocal:        0,
		servedFromProvider: 0,
	}
}

func (s *MainService) SetSource(url string) (string, error) {
	return s.externalProvider.SetUrl(url)
}

func (s *MainService) Import(data ImportRequest) (ImportResponse, error) {
	var parsedData []ProviderResponse
	for _, dataStr := range data.Units {
		var parsed ProviderResponse
		if err := json.Unmarshal(*dataStr, &parsed); err == nil {
			parsedData = append(parsedData, parsed)
		}
	}
	dropped := s.cacheService.ResetData(parsedData)

	return ImportResponse{
		Imported: int32(s.cacheService.TotalItems()),
		Skipped:  int32(len(data.Units) - len(parsedData)),
		Dropped:  dropped,
	}, nil
}

func (s *MainService) GetUnit(unitId string) (UnitData, error) {
	cacheData, ok := s.cacheService.Get(unitId)
	if ok && cacheData.IsDeleted {
		return UnitData{}, ErrServiceUnitNotFound
	}

	if ok && !s.isStale(cacheData.Unit) {
		s.servedLocal++

		return UnitData{
			Data:         cacheData.Unit,
			ReceivedFrom: SourceLocal,
		}, nil
	}
	ctx := context.TODO()
	providerData, err := s.externalProvider.RequestData(ctx, unitId) // add timeout and shit
	switch err {
	case nil:
		// pass
	case ErrProviderRequestCanceled:
		// pass (log in externalProvider)
	case ErrProviderInvalidResponse:
		// pass (log in externalProvider)
	case ErrProviderUnitNotFound:
		log.Printf("unit %s not found on provider side", unitId)
		return UnitData{}, ErrServiceUnitNotFound
	case ErrProviderTooManyRequests:
		return UnitData{}, ErrServiceTooManyRequests // TODO: add retry and delay startegy
	default:
		log.Println(err)
		return UnitData{}, err
	}
	if ok := s.cacheService.Set(providerData.Unit, providerData); !ok {
		log.Println("Failed to store unit data in cache")
		return UnitData{}, ErrServiceCacheFailure
	}

	s.servedFromProvider++

	return UnitData{
		Data:         providerData,
		ReceivedFrom: SourceProvider,
	}, nil
}

func (s *MainService) DeleteUnit(unitId string) error {
	ok := s.cacheService.Delete(unitId)
	if !ok {
		return ErrServiceUnitNotFound
	}
	return nil
}

func (s *MainService) Summary(param string, fleetId string) SummaryResponse {
	initialized := false
	totalItems := 0
	missingParameterCount := 0
	notConvertibleCount := 0
	var (
		min, max, summ float64
	)
	for _, val := range s.cacheService.Data {
		if fleetId != "" {
			if val.Unit.Fleet != fleetId {
				continue
			}
		}
		paramVal, ok := val.Unit.Params[param]
		if !ok {
			missingParameterCount++
			continue
		}

		paramValAsFloat, ok := paramVal.(float64)
		if !ok {
			notConvertibleCount++
			continue
		}

		if !initialized {
			min = paramValAsFloat
			max = paramValAsFloat
			initialized = true
		} else {
			if paramValAsFloat < min {
				min = paramValAsFloat
			} else if paramValAsFloat > max {
				max = paramValAsFloat
			}
		}

		totalItems++
		summ += paramValAsFloat

	}

	if missingParameterCount > 0 || notConvertibleCount > 0 {
		log.Printf("Summary warnigns:\n    parameter %s is missing: %d\n   parameter %s value is not convertible to float: %d\n", param, missingParameterCount, param, notConvertibleCount)
	}

	var avg float64 = 0
	if totalItems != 0 {
		avg = summ / float64(totalItems)
	}

	return SummaryResponse{
		Param: param,
		Fleet: fleetId,
		Units: int32(totalItems),
		Min:   min,
		Max:   max,
		Avg:   avg,
	}
}

func (s *MainService) GetStats() StatsResponse {
	activeUnits := 0
	for _, v := range s.cacheService.Data {
		if !v.IsDeleted {
			activeUnits++
		}
	}
	providerRequests := s.externalProvider.TotalRequests()

	return StatsResponse{
		ServedLocal:        s.servedLocal,
		ServedFromProvider: s.servedFromProvider,
		ProviderReads:      providerRequests,
		Units:              activeUnits,
	}

}

func (s *MainService) isStale(data ProviderResponse) bool {
	// TODO: check if is stale
	return false
}
