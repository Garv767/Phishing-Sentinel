package main

import "testing"

func TestParseOriginsDefaults(t *testing.T) {
    set := parseOrigins("")
    if !set["https://phishing-sentinel.netlify.app"] {
        t.Error("expected netlify origin in defaults")
    }
    if !set["http://localhost:5173"] {
        t.Error("expected localhost dev origin in defaults")
    }
    if set["https://evil.example.com"] {
        t.Error("unexpected origin allowed by defaults")
    }
}

func TestParseOriginsExplicit(t *testing.T) {
    set := parseOrigins(" https://a.com , https://b.com ,")
    if !set["https://a.com"] || !set["https://b.com"] {
        t.Errorf("expected a.com and b.com to be allowed, got %v", set)
    }
    // Defaults must not leak in when an explicit list is provided.
    if set["https://phishing-sentinel.netlify.app"] {
        t.Error("default origin leaked into explicit allowlist")
    }
    if len(set) != 2 {
        t.Errorf("expected 2 origins, got %d (%v)", len(set), set)
    }
}
