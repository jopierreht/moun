// Package cache provides Redis-based caching and pub/sub functionality.
package cache

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"moun/internal/common"
	"moun/internal/config"

	"github.com/redis/go-redis/v9"
)

var (
	Client *redis.Client
	ctx    = context.Background()

	ErrCacheMiss = errors.New("cache miss")
	ErrCacheFail = errors.New("cache operation failed")
)

// Key prefixes for different cache types
const (
	PrefixSession   = "session:"
	PrefixRateLimit = "ratelimit:"
	PrefixUser      = "user:"
	PrefixFeed      = "feed:"
	PrefixOnline    = "online:"
)

// Connect initializes the Redis connection
func Connect(cfg *config.RedisConfig) error {
	Client = redis.NewClient(&redis.Options{
		Addr:         cfg.URL,
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,
	})

	// Test connection
	if err := Client.Ping(ctx).Err(); err != nil {
		return err
	}

	common.LogInfo("Connected to Redis at %s", cfg.URL)
	return nil
}

// Close closes the Redis connection
func Close() error {
	if Client != nil {
		return Client.Close()
	}
	return nil
}

// Health checks Redis connectivity
func Health() error {
	if Client == nil {
		return errors.New("redis client not initialized")
	}
	return Client.Ping(ctx).Err()
}

// --- Generic Cache Operations ---

// Set stores a value with optional expiration
func Set(key string, value interface{}, expiration time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return Client.Set(ctx, key, data, expiration).Err()
}

// Get retrieves a value and unmarshals into dest
func Get(key string, dest interface{}) error {
	data, err := Client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return ErrCacheMiss
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}

// Delete removes a key
func Delete(key string) error {
	return Client.Del(ctx, key).Err()
}

// Exists checks if a key exists
func Exists(key string) (bool, error) {
	n, err := Client.Exists(ctx, key).Result()
	return n > 0, err
}

// --- Session Cache ---

type SessionData struct {
	UserID    uint   `json:"user_id"`
	Username  string `json:"username"`
	ExpiresAt int64  `json:"expires_at"`
}

// SetSession caches a user session
func SetSession(token string, session *SessionData, expiration time.Duration) error {
	return Set(PrefixSession+token, session, expiration)
}

// GetSession retrieves a cached session
func GetSession(token string) (*SessionData, error) {
	var session SessionData
	if err := Get(PrefixSession+token, &session); err != nil {
		return nil, err
	}
	return &session, nil
}

// DeleteSession removes a session from cache
func DeleteSession(token string) error {
	return Delete(PrefixSession + token)
}

// --- Rate Limiting ---

// RateLimitResult contains rate limit check result
type RateLimitResult struct {
	Allowed   bool
	Remaining int64
	ResetAt   time.Time
}

// CheckRateLimit implements sliding window rate limiting
func CheckRateLimit(key string, limit int64, window time.Duration) (*RateLimitResult, error) {
	fullKey := PrefixRateLimit + key
	now := time.Now()
	windowStart := now.Add(-window).UnixMilli()

	pipe := Client.Pipeline()

	// Remove old entries outside the window
	pipe.ZRemRangeByScore(ctx, fullKey, "0", toString(windowStart))

	// Count current entries
	countCmd := pipe.ZCard(ctx, fullKey)

	// Add current request
	pipe.ZAdd(ctx, fullKey, redis.Z{
		Score:  float64(now.UnixMilli()),
		Member: now.UnixNano(),
	})

	// Set expiration on the key
	pipe.Expire(ctx, fullKey, window)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return nil, err
	}

	count := countCmd.Val()
	allowed := count < limit

	return &RateLimitResult{
		Allowed:   allowed,
		Remaining: max(0, limit-count-1),
		ResetAt:   now.Add(window),
	}, nil
}

// --- Online Status ---

// SetOnline marks a user as online with TTL
func SetOnline(userID uint, ttl time.Duration) error {
	key := PrefixOnline + toString(int64(userID))
	return Client.Set(ctx, key, time.Now().Unix(), ttl).Err()
}

// IsOnline checks if a user is online
func IsOnline(userID uint) (bool, error) {
	key := PrefixOnline + toString(int64(userID))
	return Exists(key)
}

// GetOnlineUsers returns online user IDs from a list
func GetOnlineUsers(userIDs []uint) ([]uint, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}

	keys := make([]string, len(userIDs))
	for i, id := range userIDs {
		keys[i] = PrefixOnline + toString(int64(id))
	}

	results, err := Client.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, err
	}

	online := make([]uint, 0)
	for i, result := range results {
		if result != nil {
			online = append(online, userIDs[i])
		}
	}
	return online, nil
}

// --- Pub/Sub for Real-Time Events ---

// Publish sends a message to a channel
func Publish(channel string, message interface{}) error {
	data, err := json.Marshal(message)
	if err != nil {
		return err
	}
	return Client.Publish(ctx, channel, data).Err()
}

// Subscribe returns a subscription to channels
func Subscribe(channels ...string) *redis.PubSub {
	return Client.Subscribe(ctx, channels...)
}

// Helper functions
func toString(n int64) string {
	return json.Number(json.Number(n).String()).String()
}

func max(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

