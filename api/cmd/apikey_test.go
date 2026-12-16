package main

import (
    "strings"
    "testing"
)

func TestGenerateAPIKey(t *testing.T) {
    full, prefix, hash, err := generateAPIKey()
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if !strings.HasPrefix(full, "ps_live_") {
        t.Errorf("full key should start with ps_live_, got %q", full)
    }
    if !strings.HasPrefix(full, prefix) {
        t.Errorf("prefix %q is not a prefix of full key %q", prefix, full)
    }
    if hashKey(full) != hash {
        t.Error("returned hash does not match hashKey(full)")
    }

    full2, _, _, _ := generateAPIKey()
    if full == full2 {
        t.Error("two generated keys should differ")
    }
}

func TestLimitForTier(t *testing.T) {
    if limitForTier("free") != 30 {
        t.Errorf("free limit = %d, want 30", limitForTier("free"))
    }
    if limitForTier("enterprise") != 6000 {
        t.Errorf("enterprise limit = %d, want 6000", limitForTier("enterprise"))
    }
    if limitForTier("nonsense") != limitForTier("free") {
        t.Error("unknown tier should fall back to free limit")
    }
}

func TestRateLimiterEnforcesBudget(t *testing.T) {
    rl := newRateLimiter()
    limit := limitForTier("free") // 30/min

    allowed := 0
    for i := 0; i < limit+5; i++ {
        ok, _ := rl.allow(1, "free")
        if ok {
            allowed++
        }
    }
    if allowed != limit {
        t.Errorf("allowed %d requests, want %d (burst = per-minute budget)", allowed, limit)
    }

    // The next request should be denied with a positive retry hint.
    ok, retry := rl.allow(1, "free")
    if ok {
        t.Error("expected request to be denied after budget exhausted")
    }
    if retry <= 0 {
        t.Error("expected a positive Retry-After duration")
    }

    // A different key has its own independent bucket.
    if ok, _ := rl.allow(2, "free"); !ok {
        t.Error("a separate key should not be rate-limited by another key's usage")
    }
}
