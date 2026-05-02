// Package cache defines the domain contract for generic caching.
package cache

// Cache provides read access to a distributed key-value store.
type Cache interface {
	GetString(key string) (string, error)
	GetInt(key string) (int, error)
}
