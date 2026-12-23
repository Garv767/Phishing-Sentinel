// Data structures for the ML Service communication
package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "os"
    "time"
)

// mlServiceURL resolves the ML inference endpoint from the environment so it is
// not hardcoded. Falls back to the hosted Render instance.
func mlServiceURL() string {
    if v := os.Getenv("ML_SERVICE_URL"); v != "" {
        return v
    }
    return "https://phishing-sentinel-ml-service.onrender.com/analyze"
}

// mlClient has a bounded timeout so a slow/cold ML service does not hang the
// gateway request indefinitely.
var mlClient = &http.Client{Timeout: 20 * time.Second}

// What the Chrome extension sends to Go.
//
// Privacy-preserving path: the extension extracts the 16-feature vector locally
// and sends `features` only (raw page HTML never leaves the device). The legacy
// `dom_content` path is still accepted as a fallback for older clients, where
// the ML service extracts features server-side.
type AnalysisRequest struct {
    URL        string                 `json:"url" binding:"required"`
    Features   map[string]interface{} `json:"features"`
    DOMContent string                 `json:"dom_content"`
    Metadata   map[string]interface{} `json:"metadata"`
}

// What Go sends back to the Chrome extension (and saves to Supabase)
type AnalysisResponse struct {
    IsSpoof         bool     `json:"is_spoof"`
    ConfidenceScore float64  `json:"confidence_score"`
    ThreatLevel     string   `json:"threat_level"`
    Anomalies       []string `json:"detected_anomalies"`
}

// What the Python ML Service actually returns
type PythonMLResponse struct {
    Verdict             string                 `json:"verdict"`
    PhishingProbability float64                `json:"phishing_probability"`
    AnalyzedFeatures    map[string]interface{} `json:"analyzed_features"`
}

// Function to call your Python ML service
func forwardToMLService(data AnalysisRequest) (*AnalysisResponse, error) {
    // 1. Build the ML payload. Prefer the locally-extracted feature vector
    //    (privacy-preserving); fall back to forwarding raw HTML for legacy
    //    clients so the ML service can extract features server-side.
    mlPayload := map[string]interface{}{
        "url": data.URL,
    }
    if len(data.Features) > 0 {
        mlPayload["features"] = data.Features
    } else {
        mlPayload["html"] = data.DOMContent
    }

    jsonData, err := json.Marshal(mlPayload)
    if err != nil {
        return nil, err
    }

    resp, err := mlClient.Post(mlServiceURL(), "application/json", bytes.NewBuffer(jsonData))
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return nil, err
    }

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("ml service returned status %d: %s", resp.StatusCode, string(body))
    }

    // 2. Parse the exact Python response
    var pyResp PythonMLResponse
    if err := json.Unmarshal(body, &pyResp); err != nil {
        return nil, fmt.Errorf("decoding ml response: %w", err)
    }

    result := AnalysisResponse{
        IsSpoof:         pyResp.Verdict == "Phishing",
        ConfidenceScore: pyResp.PhishingProbability,
        ThreatLevel:     deriveThreatLevel(pyResp.PhishingProbability),
        Anomalies:       deriveAnomalies(pyResp.AnalyzedFeatures),
    }

    return &result, nil
}

// deriveThreatLevel maps the model's phishing probability (0-100) to a tier,
// independent of the binary Verdict label:
//
//	< 40  -> "Low"    (likely legitimate, negligible risk)
//	< 70  -> "Medium" (suspicious, warrants caution)
//	>= 70 -> "High"   (high-confidence phishing, block triggered)
func deriveThreatLevel(p float64) string {
    switch {
    case p >= 70:
        return "High"
    case p >= 40:
        return "Medium"
    default:
        return "Low"
    }
}

// asFloat coerces a JSON-decoded feature value (which may arrive as float64,
// int, or bool) into a float64 for threshold comparisons.
func asFloat(v interface{}) float64 {
    switch n := v.(type) {
    case float64:
        return n
    case int:
        return float64(n)
    case bool:
        if n {
            return 1
        }
        return 0
    }
    return 0
}

// deriveAnomalies turns the ML service's raw feature map into a human-readable
// list of the specific signals that contributed to the verdict. This is what
// the extension overlay and dashboard surface to the user, instead of a blank
// "detected_anomalies" array.
func deriveAnomalies(features map[string]interface{}) []string {
    anomalies := make([]string, 0, 6)
    if features == nil {
        return anomalies
    }

    flag := func(key, label string) {
        if asFloat(features[key]) >= 1 {
            anomalies = append(anomalies, label)
        }
    }

    flag("has_ip", "IP address used in place of a hostname")
    flag("has_at_symbol", "'@' symbol in URL (credential obfuscation)")
    flag("has_sensitive_words", "Sensitive keywords in URL (login/verify/secure)")
    flag("has_password_field", "Password field present on page")
    flag("has_hidden_iframe", "Hidden iframe detected")
    flag("suspicious_form_action", "Form submits to a cross-domain host")

    if asFloat(features["num_subdomains"]) >= 3 {
        anomalies = append(anomalies, "Excessive subdomain nesting")
    }
    if asFloat(features["url_length"]) > 75 {
        anomalies = append(anomalies, "Unusually long URL")
    }
    if asFloat(features["external_link_ratio"]) > 0.5 {
        anomalies = append(anomalies, "High ratio of external links")
    }
    if asFloat(features["empty_links_ratio"]) > 0.5 {
        anomalies = append(anomalies, "Many empty/placeholder links")
    }
    if asFloat(features["script_to_content_ratio"]) > 2 {
        anomalies = append(anomalies, "High script-to-content ratio")
    }

    return anomalies
}