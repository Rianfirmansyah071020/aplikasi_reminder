package middleware

import (
	"fmt"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
)

type loginRateLimitBucket struct {
	Count     int
	ResetAt   time.Time
	UpdatedAt time.Time
}

// LoginRateLimiter is a lightweight in-memory limiter for the login endpoint.
// It avoids the external Fiber limiter dependency that requires generated msgp
// checksum entries while still protecting /api/login from basic brute-force bursts.
//
// Key format intentionally combines IP and username so repeated attempts against
// one username are throttled without blocking all users behind the same NAT too fast.
func LoginRateLimiter(maxAttempts int, window time.Duration) fiber.Handler {
	if maxAttempts <= 0 {
		maxAttempts = 10
	}
	if window <= 0 {
		window = 5 * time.Minute
	}

	var mu sync.Mutex
	buckets := make(map[string]*loginRateLimitBucket)
	cleanupEvery := 256
	requestCount := 0

	return func(c *fiber.Ctx) error {
		now := time.Now()
		username := string(c.FormValue("username"))
		if username == "" {
			username = string(c.FormValue("email"))
		}
		if username == "" {
			username = "unknown"
		}

		key := fmt.Sprintf("%s:%s", c.IP(), username)

		mu.Lock()
		requestCount++
		if requestCount%cleanupEvery == 0 {
			for k, bucket := range buckets {
				if now.After(bucket.ResetAt.Add(window)) {
					delete(buckets, k)
				}
			}
		}

		bucket, exists := buckets[key]
		if !exists || now.After(bucket.ResetAt) {
			bucket = &loginRateLimitBucket{Count: 0, ResetAt: now.Add(window), UpdatedAt: now}
			buckets[key] = bucket
		}

		bucket.Count++
		bucket.UpdatedAt = now
		remaining := maxAttempts - bucket.Count
		resetSeconds := int(time.Until(bucket.ResetAt).Seconds())
		if resetSeconds < 0 {
			resetSeconds = 0
		}

		c.Set("X-RateLimit-Limit", fmt.Sprintf("%d", maxAttempts))
		if remaining < 0 {
			remaining = 0
		}
		c.Set("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))
		c.Set("X-RateLimit-Reset", fmt.Sprintf("%d", resetSeconds))

		if bucket.Count > maxAttempts {
			mu.Unlock()
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"message": "Terlalu banyak percobaan login. Coba lagi beberapa saat.",
			})
		}
		mu.Unlock()

		return c.Next()
	}
}
