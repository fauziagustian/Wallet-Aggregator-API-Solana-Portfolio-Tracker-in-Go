package redis

import "log"

// CacheService stub — belum implementasi Redis sesungguhnya
type CacheService struct{}

// NewCacheService stub
func NewCacheService() *CacheService {
    log.Println("⚠️ Redis belum diaktifkan — cache hanya dummy.")
    return &CacheService{}
}

// SetCache dummy
func (c *CacheService) SetCache(key string, value any, ttlSeconds int) error {
    log.Printf("[DummyCache] Set %s (TTL %ds)\n", key, ttlSeconds)
    return nil
}

// GetCache dummy
func (c *CacheService) GetCache(key string) (any, error) {
    log.Printf("[DummyCache] Get %s (no cache found)\n", key)
    return nil, nil
}


// type CacheService struct {
//     Client *redis.Client
// }

// func NewCacheService(client *redis.Client) *CacheService {
//     return &CacheService{Client: client}
// }

// func (c *CacheService) SetCache(key string, value any, ttlSeconds int) error {
//     ctx := context.Background()
//     return c.Client.Set(ctx, key, value, time.Duration(ttlSeconds)*time.Second).Err()
// }

// func (c *CacheService) GetCache(key string) (string, error) {
//     ctx := context.Background()
//     return c.Client.Get(ctx, key).Result()
// }