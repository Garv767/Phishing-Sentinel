package main

import (
    "reflect"
    "testing"
)

func TestDeriveThreatLevel(t *testing.T) {
    cases := []struct {
        prob float64
        want string
    }{
        {0, "Low"},
        {39.9, "Low"},
        {40, "Medium"},
        {69.99, "Medium"},
        {70, "High"},
        {94.2, "High"},
        {100, "High"},
    }
    for _, c := range cases {
        if got := deriveThreatLevel(c.prob); got != c.want {
            t.Errorf("deriveThreatLevel(%v) = %q, want %q", c.prob, got, c.want)
        }
    }
}

func TestAsFloat(t *testing.T) {
    cases := []struct {
        in   interface{}
        want float64
    }{
        {float64(3.5), 3.5},
        {int(2), 2},
        {true, 1},
        {false, 0},
        {"not-a-number", 0},
        {nil, 0},
    }
    for _, c := range cases {
        if got := asFloat(c.in); got != c.want {
            t.Errorf("asFloat(%v) = %v, want %v", c.in, got, c.want)
        }
    }
}

func TestDeriveAnomalies(t *testing.T) {
    t.Run("nil features", func(t *testing.T) {
        if got := deriveAnomalies(nil); len(got) != 0 {
            t.Errorf("expected empty slice, got %v", got)
        }
    })

    t.Run("clean page has no anomalies", func(t *testing.T) {
        features := map[string]interface{}{
            "has_ip": float64(0), "has_at_symbol": float64(0),
            "has_sensitive_words": float64(0), "has_password_field": float64(0),
            "has_hidden_iframe": float64(0), "suspicious_form_action": float64(0),
            "num_subdomains": float64(1), "url_length": float64(20),
            "external_link_ratio": float64(0.1), "empty_links_ratio": float64(0.0),
            "script_to_content_ratio": float64(0.3),
        }
        if got := deriveAnomalies(features); len(got) != 0 {
            t.Errorf("expected no anomalies, got %v", got)
        }
    })

    t.Run("suspicious page flags the right signals", func(t *testing.T) {
        features := map[string]interface{}{
            "has_ip":                  float64(1),
            "has_password_field":      float64(1),
            "suspicious_form_action":  float64(1),
            "num_subdomains":          float64(4),
            "url_length":              float64(120),
            "external_link_ratio":     float64(0.8),
            "script_to_content_ratio": float64(5),
        }
        got := deriveAnomalies(features)
        want := []string{
            "IP address used in place of a hostname",
            "Password field present on page",
            "Form submits to a cross-domain host",
            "Excessive subdomain nesting",
            "Unusually long URL",
            "High ratio of external links",
            "High script-to-content ratio",
        }
        if !reflect.DeepEqual(got, want) {
            t.Errorf("deriveAnomalies mismatch:\n got  %v\n want %v", got, want)
        }
    })
}
