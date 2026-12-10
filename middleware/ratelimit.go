package middleware

import (
    "net/http"
    "sync"
    "time"

    "github.com/gin-gonic/gin"
    "golang.org/x/time/rate"
)

type clientLimiter struct {
    limiter  *rate.Limiter
    lastSeen time.Time
}

var (
    clients = make(map[string]*clientLimiter)
    mu      sync.Mutex
)

func getLimiter(clientIP string) *rate.Limiter {
    mu.Lock()
    defer mu.Unlock()

    // Remove inactive clients
    for ip, client := range clients {
        if time.Since(client.lastSeen) > 10*time.Minute {
            delete(clients, ip)
        }
    }

    client, exists := clients[clientIP]

    if !exists {
        limiter := rate.NewLimiter(rate.Limit(1), 5)

        clients[clientIP] = &clientLimiter{
            limiter:  limiter,
            lastSeen: time.Now(),
        }

        return limiter
    }

    client.lastSeen = time.Now()

    return client.limiter
}

func RateLimitMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        clientIP := c.ClientIP()

        limiter := getLimiter(clientIP)

        if !limiter.Allow() {
            c.Header("Retry-After", "1")

            c.JSON(http.StatusTooManyRequests, gin.H{
                "error": "Rate limit exceeded - Too many requests ! Please try again.",
            })

            c.Abort()
            return
        }

        c.Next()
    }
}