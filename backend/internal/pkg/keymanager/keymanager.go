package keymanager

import (
	"fmt"
	"log"
	"strings"
	"sync"
	"time"
)

// KeyManager handles API key rotation with exhaustion tracking and cooldown.
// Adapted from aiclaystudio's keyManager.ts pattern.
type KeyManager struct {
	mu           sync.RWMutex
	keys         []string
	currentIndex int
	exhausted    map[string]time.Time // key -> time when it was exhausted
	cooldown     time.Duration
	name         string // label for logging e.g. "Gemini", "Groq"
}

// New creates a KeyManager from a comma-separated list of keys.
func New(name string, commaSeparatedKeys string, cooldown time.Duration) *KeyManager {
	raw := strings.Split(commaSeparatedKeys, ",")
	var keys []string
	seen := make(map[string]bool)
	for _, k := range raw {
		k = strings.TrimSpace(k)
		if k != "" && !seen[k] {
			keys = append(keys, k)
			seen[k] = true
		}
	}

	if cooldown == 0 {
		cooldown = 60 * time.Second
	}

	log.Printf("[KeyManager:%s] Initialized with %d keys", name, len(keys))

	return &KeyManager{
		keys:      keys,
		exhausted: make(map[string]time.Time),
		cooldown:  cooldown,
		name:      name,
	}
}

// Count returns the total number of keys available.
func (km *KeyManager) Count() int {
	km.mu.RLock()
	defer km.mu.RUnlock()
	return len(km.keys)
}

// GetCurrentKey returns the current active key, or empty string if none.
func (km *KeyManager) GetCurrentKey() string {
	km.mu.RLock()
	defer km.mu.RUnlock()
	if len(km.keys) == 0 {
		return ""
	}
	return km.keys[km.currentIndex]
}

// FindNextAvailable finds the next non-exhausted key. Returns empty string if all exhausted.
func (km *KeyManager) FindNextAvailable() string {
	km.mu.Lock()
	defer km.mu.Unlock()

	if len(km.keys) == 0 {
		return ""
	}

	now := time.Now()
	for attempts := 0; attempts < len(km.keys); attempts++ {
		key := km.keys[km.currentIndex]

		// Check if exhausted and still in cooldown
		if exhaustedAt, found := km.exhausted[key]; found {
			if now.Sub(exhaustedAt) > km.cooldown {
				// Cooldown expired, remove from exhausted
				delete(km.exhausted, key)
				return key
			}
			// Still in cooldown, try next
			km.currentIndex = (km.currentIndex + 1) % len(km.keys)
			continue
		}

		return key
	}

	// All keys exhausted
	return ""
}

// MarkExhausted marks a key as rate-limited and rotates to the next one.
func (km *KeyManager) MarkExhausted(key string) {
	km.mu.Lock()
	defer km.mu.Unlock()

	km.exhausted[key] = time.Now()
	if len(km.keys) > 1 {
		km.currentIndex = (km.currentIndex + 1) % len(km.keys)
	}

	log.Printf("[KeyManager:%s] Key ...%s marked exhausted (rate limited). Cooldown: %v. Exhausted: %d/%d",
		km.name,
		key[max(0, len(key)-6):],
		km.cooldown,
		len(km.exhausted),
		len(km.keys),
	)
}

// AllExhausted returns true if all keys are currently rate-limited.
func (km *KeyManager) AllExhausted() bool {
	km.mu.RLock()
	defer km.mu.RUnlock()

	if len(km.keys) == 0 {
		return true
	}

	now := time.Now()
	for _, key := range km.keys {
		if exhaustedAt, found := km.exhausted[key]; !found || now.Sub(exhaustedAt) > km.cooldown {
			return false
		}
	}
	return true
}

// IsRateLimitError checks if an error is a rate limit or quota exceeded error.
func IsRateLimitError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "429") ||
		strings.Contains(msg, "rate limit") ||
		strings.Contains(msg, "resource exhausted") ||
		strings.Contains(msg, "quota") ||
		strings.Contains(msg, "too many requests")
}

// IsPermissionError checks if an error is a permission/auth error.
func IsPermissionError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "403") ||
		strings.Contains(msg, "permission") ||
		strings.Contains(msg, "api key not valid") ||
		strings.Contains(msg, "invalid api key")
}

// ExecuteWithRotation runs an operation, rotating keys on rate limit errors.
// Returns the result once successful or an error if all keys are exhausted.
func ExecuteWithRotation[T any](km *KeyManager, operation func(apiKey string) (T, error)) (T, error) {
	maxAttempts := max(km.Count(), 3)

	for attempt := 0; attempt < maxAttempts; attempt++ {
		currentKey := km.FindNextAvailable()
		if currentKey == "" {
			var zero T
			return zero, fmt.Errorf("[%s] all %d API keys are rate-limited", km.name, km.Count())
		}

		result, err := operation(currentKey)
		if err == nil {
			return result, nil
		}

		if IsRateLimitError(err) || IsPermissionError(err) {
			km.MarkExhausted(currentKey)
			log.Printf("[KeyManager:%s] Attempt %d/%d failed (rate limit), rotating...",
				km.name, attempt+1, maxAttempts)
			continue
		}

		// Non-rate-limit error, don't retry
		var zero T
		return zero, err
	}

	var zero T
	return zero, fmt.Errorf("[%s] all API keys exhausted after %d attempts", km.name, maxAttempts)
}
