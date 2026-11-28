package main

type (
	CacheItem struct {
		Unit      ProviderResponse
		IsDeleted bool
	}

	CacheService struct {
		Data map[string]CacheItem
	}
)

func NewCacheService() *CacheService {
	return &CacheService{
		Data: make(map[string]CacheItem),
	}
}

func (s *CacheService) Get(key string) (CacheItem, bool) {
	data, ok := s.Data[key]
	if !ok {
		return CacheItem{}, false
	}
	return data, true
}

func (s *CacheService) Set(key string, data ProviderResponse) bool {
	s.Data[key] = CacheItem{
		IsDeleted: false,
		Unit:      data,
	}
	return true
}

func (s *CacheService) Delete(key string) bool {
	data, ok := s.Data[key]
	if !ok || data.IsDeleted {
		return false
	}

	s.Data[key] = CacheItem{
		IsDeleted: true,
		Unit:      data.Unit,
	}
	return true
}

func (s *CacheService) TotalItems() int {
	return len(s.Data)
}

func (s *CacheService) ResetData(data []ProviderResponse) int32 {
	newData := make(map[string]CacheItem)
	for _, v := range data {
		newData[v.Unit] = CacheItem{
			IsDeleted: false,
			Unit:      v,
		}
	}

	var dropped int32 = 0
	for key := range s.Data {
		if oldVal, ok := newData[key]; !ok || oldVal.IsDeleted {
			dropped++
		}
	}

	s.Data = newData
	return dropped
}
