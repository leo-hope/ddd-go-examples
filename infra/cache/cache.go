// Package cache provides a stub cache implementation.
package cache

import "log/slog"

// CacheImpl is a no-op cache used for demo purposes.
type CacheImpl struct{}

func New() *CacheImpl { return &CacheImpl{} }

func (c *CacheImpl) GetString(key string) (string, error) {
	slog.Debug("cache.GetString", "key", key)
	return "", nil
}

func (c *CacheImpl) GetInt(key string) (int, error) {
	slog.Debug("cache.GetInt", "key", key)
	return 0, nil
}
