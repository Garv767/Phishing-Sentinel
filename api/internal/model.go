// api/internal/model.go
package internal

import "time"

type User struct {
    ID       uint   `gorm:"primaryKey" json:"id"`
    Email    string `gorm:"unique;not null" json:"email"`
    Name     string `json:"name"`
    Password string `json:"-"` // Never return password in JSON
    Scans    []ScanLog
}

type ScanLog struct {
    ID              uint      `gorm:"primaryKey" json:"id"`
    UserID          uint      `json:"user_id"`
    URL             string    `json:"url"`
    IsSpoof         bool      `json:"is_spoof"`
    ConfidenceScore float64   `json:"confidence_score"`
    ThreatLevel     string    `json:"threat_level"`
    Timestamp       time.Time `json:"timestamp"`
}

// APIKey is a programmatic credential for the public /v1 API (API-as-a-service).
// Only a SHA-256 hash of the key is stored; the plaintext key is shown to the
// user exactly once at creation time.
type APIKey struct {
    ID         uint       `gorm:"primaryKey" json:"id"`
    UserID     uint       `json:"user_id"`
    Name       string     `json:"name"`
    Prefix     string     `json:"prefix"`         // display-only, e.g. "ps_live_a1b2c3"
    KeyHash    string     `gorm:"index" json:"-"` // sha256 hex of the full key
    Tier       string     `json:"tier"`           // free | pro | enterprise
    LastUsedAt *time.Time `json:"last_used_at"`
    RevokedAt  *time.Time `json:"revoked_at"`
    CreatedAt  time.Time  `json:"created_at"`
}