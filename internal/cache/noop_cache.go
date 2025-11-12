package cache

// NoOpCache implements the Cache interface but does nothing
// Used when caching is disabled
type NoOpCache struct{}

// NewNoOpCache creates a new no-op cache instance
func NewNoOpCache() *NoOpCache {
	return &NoOpCache{}
}

// Get always returns not found
func (c *NoOpCache) Get(key string) (string, bool) {
	return "", false
}

// Set does nothing
func (c *NoOpCache) Set(key string, value string) error {
	return nil
}

// Clear does nothing
func (c *NoOpCache) Clear() error {
	return nil
}

// Size always returns 0
func (c *NoOpCache) Size() int {
	return 0
}

// Stats always returns 0 hits and 0 misses
func (c *NoOpCache) Stats() (hits, misses int64) {
	return 0, 0
}
