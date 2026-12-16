package main

import (
    "crypto/rand"
    "crypto/sha256"
    "encoding/hex"
    "net/http"
    "strconv"
    "sync"
    "time"

    "github.com/gin-gonic/gin"

    "phishing-sentinel/internal"
)

// --- Tiers & limits ---------------------------------------------------------

// tierLimits maps a plan tier to its allowed requests-per-minute on the public
// /v1 API. These are the enforcement knobs behind the pricing in BUSINESS.md.
var tierLimits = map[string]int{
    "free":       30,
    "pro":        600,
    "enterprise": 6000,
}

func limitForTier(tier string) int {
    if n, ok := tierLimits[tier]; ok {
        return n
    }
    return tierLimits["free"]
}

// --- Key generation ---------------------------------------------------------

// generateAPIKey returns (fullKey, prefix, hash). The full key is shown to the
// user once; only the hash is persisted.
func generateAPIKey() (full, prefix, hash string, err error) {
    buf := make([]byte, 24)
    if _, err = rand.Read(buf); err != nil {
        return "", "", "", err
    }
    body := hex.EncodeToString(buf)
    full = "ps_live_" + body
    prefix = "ps_live_" + body[:6]
    hash = hashKey(full)
    return full, prefix, hash, nil
}

func hashKey(full string) string {
    sum := sha256.Sum256([]byte(full))
    return hex.EncodeToString(sum[:])
}

// --- Rate limiting (token bucket, per key) ----------------------------------

type bucket struct {
    tokens float64
    last   time.Time
}

type rateLimiter struct {
    mu      sync.Mutex
    buckets map[uint]*bucket
}

func newRateLimiter() *rateLimiter {
    return &rateLimiter{buckets: make(map[uint]*bucket)}
}

// allow reports whether a request for keyID is permitted under its tier's
// per-minute budget, and if not, how long until a token is available.
func (rl *rateLimiter) allow(keyID uint, tier string) (bool, time.Duration) {
    perMin := float64(limitForTier(tier))
    ratePerSec := perMin / 60.0
    burst := perMin // allow a full minute's worth as burst

    rl.mu.Lock()
    defer rl.mu.Unlock()

    now := time.Now()
    b, ok := rl.buckets[keyID]
    if !ok {
        rl.buckets[keyID] = &bucket{tokens: burst - 1, last: now}
        return true, 0
    }

    // Refill based on elapsed time.
    elapsed := now.Sub(b.last).Seconds()
    b.tokens = minFloat(burst, b.tokens+elapsed*ratePerSec)
    b.last = now

    if b.tokens >= 1 {
        b.tokens -= 1
        return true, 0
    }

    needed := (1 - b.tokens) / ratePerSec
    return false, time.Duration(needed * float64(time.Second))
}

func minFloat(a, b float64) float64 {
    if a < b {
        return a
    }
    return b
}

var limiter = newRateLimiter()

// --- Middleware -------------------------------------------------------------

// APIKeyMiddleware authenticates the public /v1 API via the X-API-Key header and
// enforces per-tier rate limits. On success it sets userID (so existing handlers
// that read it work unchanged) and the key's tier.
func APIKeyMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        raw := c.GetHeader("X-API-Key")
        if raw == "" {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "X-API-Key header required"})
            return
        }

        var key internal.APIKey
        err := db.Where("key_hash = ? AND revoked_at IS NULL", hashKey(raw)).First(&key).Error
        if err != nil {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid or revoked API key"})
            return
        }

        if ok, retryAfter := limiter.allow(key.ID, key.Tier); !ok {
            c.Header("Retry-After", strconv.Itoa(int(retryAfter.Seconds())+1))
            c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
                "error": "Rate limit exceeded for your plan",
                "tier":  key.Tier,
                "limit": limitForTier(key.Tier),
            })
            return
        }

        // Best-effort last-used timestamp (don't fail the request on error).
        now := time.Now()
        db.Model(&internal.APIKey{}).Where("id = ?", key.ID).Update("last_used_at", now)

        c.Set("userID", key.UserID)
        c.Set("apiTier", key.Tier)
        c.Next()
    }
}

// --- Key management handlers (JWT-authenticated dashboard routes) ------------

func handleCreateKey(c *gin.Context) {
    userID, _ := c.Get("userID")

    var req struct {
        Name string `json:"name"`
    }
    _ = c.ShouldBindJSON(&req)
    if req.Name == "" {
        req.Name = "Default key"
    }

    full, prefix, hash, err := generateAPIKey()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not generate key"})
        return
    }

    key := internal.APIKey{
        UserID:  userID.(uint),
        Name:    req.Name,
        Prefix:  prefix,
        KeyHash: hash,
        Tier:    "free", // tier upgrades are a billing/admin action
    }
    if err := db.Create(&key).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not store key"})
        return
    }

    // The full key is returned exactly once.
    c.JSON(http.StatusCreated, gin.H{
        "id":      key.ID,
        "name":    key.Name,
        "tier":    key.Tier,
        "key":     full,
        "message": "Store this key now — it will not be shown again.",
    })
}

func handleListKeys(c *gin.Context) {
    userID, _ := c.Get("userID")
    var keys []internal.APIKey
    db.Where("user_id = ?", userID).Order("created_at desc").Find(&keys)
    c.JSON(http.StatusOK, keys) // KeyHash is json:"-", so it is never exposed
}

func handleRevokeKey(c *gin.Context) {
    userID, _ := c.Get("userID")
    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid key id"})
        return
    }

    now := time.Now()
    res := db.Model(&internal.APIKey{}).
        Where("id = ? AND user_id = ? AND revoked_at IS NULL", id, userID).
        Update("revoked_at", now)

    if res.Error != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not revoke key"})
        return
    }
    if res.RowsAffected == 0 {
        c.JSON(http.StatusNotFound, gin.H{"error": "Key not found"})
        return
    }
    c.JSON(http.StatusOK, gin.H{"message": "Key revoked"})
}
