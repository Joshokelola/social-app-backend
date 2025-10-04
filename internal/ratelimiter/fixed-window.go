package ratelimiter

import (
	"sync"
	"time"
)

type clientData struct {
	count     int
	resetTime time.Time
}

type FixedWindowRateLimiter struct {
	sync.RWMutex
	clients map[string]*clientData
	limit   int
	window  time.Duration
}

func NewFixedWindowRateLimiter(limit int, window time.Duration) *FixedWindowRateLimiter {
	rl := &FixedWindowRateLimiter{
		clients: make(map[string]*clientData),
		limit:   limit,
		window:  window,
	}
	// Periodic cleanup to prevent memory leaks
	go rl.cleanup()
	return rl
}

func (rl *FixedWindowRateLimiter) Allow(ip string) (bool, time.Duration) {
	now := time.Now()

	rl.Lock()
	defer rl.Unlock()

	client, exists := rl.clients[ip]

	// Reset if window has expired
	if exists && now.After(client.resetTime) {
		client.count = 0
		client.resetTime = now.Add(rl.window)
	}

	// Create new client entry
	if !exists {
		rl.clients[ip] = &clientData{
			count:     0,
			resetTime: now.Add(rl.window),
		}
		client = rl.clients[ip]
	}

	// Check limit
	if client.count >= rl.limit {
		retryAfter := time.Until(client.resetTime)
		if retryAfter < 0 {
			retryAfter = 0
		}
		return false, retryAfter
	}

	client.count++
	return true, 0
}

func (rl *FixedWindowRateLimiter) cleanup() {
	ticker := time.NewTicker(rl.window)
	defer ticker.Stop()

	for range ticker.C {
		now := time.Now()
		rl.Lock()
		for ip, client := range rl.clients {
			if now.After(client.resetTime.Add(rl.window)) {
				delete(rl.clients, ip)
			}
		}
		rl.Unlock()
	}
}
