package cache

// Cache defines the caching interface for storing and retrieving summaries
type Cache interface {
	// Get retrieves a value from cache
	// Returns the value and true if found, empty string and false otherwise
	Get(key string) (string, bool)

	// Set stores a value in cache
	// Returns error if caching fails
	Set(key string, value string) error

	// Clear removes all cached entries
	Clear() error

	// Size returns the number of entries in memory cache
	Size() int

	// Stats returns cache hit and miss statistics
	Stats() (hits, misses int64)
}
