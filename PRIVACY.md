# 🔐 Privacy Policy & Data Flow

Phishing Sentinel inspects the pages you visit to detect phishing. Because that
means looking at page structure, we treat **data minimization as a core design
constraint**, not an afterthought. This document states exactly what is computed,
what leaves your browser, and how to keep more of it local.

> **TL;DR** — Analysis happens **on your device**. The extension computes a fixed
> 16-value numeric feature vector from the page and sends *only that vector* (plus
> a URL, which you can reduce to the origin). **The raw page HTML never leaves your
> browser.**

---

## What is analyzed

For each page, the extension computes 16 numeric features locally (see
[`extension/src/content/features.js`](extension/src/content/features.js), which
mirrors the server's [`preprocess.py`](ml-service/src/preprocess.py)):

- **URL features (9):** length, presence of an IP literal, `@` symbol, hyphen
  count, subdomain depth, Shannon entropy, digit count, query-parameter count,
  and whether sensitive keywords (`login`, `verify`, …) appear.
- **DOM features (7):** presence of a password field, hidden iframe, cross-domain
  form action, script-to-content ratio, external-link ratio, empty-link ratio,
  and total input count.

These are **aggregate counts and ratios** — not page text, not field values, not
your keystrokes.

## What leaves your browser

| Privacy mode | Sent to the server | Never sent |
|---|---|---|
| **Standard** (default) | 16-feature vector + page URL | Raw HTML, page text, form values |
| **Strict** | 16-feature vector + site **origin only** (scheme + host, no path/query) | Raw HTML, page text, form values, **URL path & query** |

You choose the mode in the extension popup, and you can turn protection off
entirely with the **Protection** toggle.

### Why a URL is sent at all
In Standard mode the URL is sent so your own dashboard can show *which* sites were
scanned (your scan history). If you'd rather not share full URLs — e.g. they may
contain tokens in the query string — use **Strict mode**, which sends only the
origin.

## Data flow

```mermaid
flowchart TD
    A[Web page in your browser] --> B[Extension content script]
    B -->|on-device| C[features.js extracts 16 numeric features]
    C --> D{Privacy mode}
    D -->|Standard| E[Send features + full URL]
    D -->|Strict| F[Send features + origin only]
    E --> G[Go API Gateway<br/>JWT auth]
    F --> G
    G --> H[ML service<br/>predicts from features]
    H --> G
    G --> I[(Supabase:<br/>URL, verdict, score, timestamp)]
    G --> B
    B -->|if phishing| J[Block overlay]

    style C fill:#052e16,stroke:#15803d,color:#fff
    style B fill:#052e16,stroke:#15803d,color:#fff
```

The **green** steps happen entirely on your device. Only the feature vector and a
URL/origin cross the network.

## What the server stores

The gateway persists one row per scan in Supabase
([`ScanLog`](api/internal/model.go)): the URL (or origin, in Strict mode), the
verdict, the confidence score, the threat level, and a timestamp — scoped to your
account via JWT. It does **not** store raw page content or the feature vector.

## Consent & control

- **Opt-out any time:** the **Protection** toggle in the popup disables scanning;
  the content script checks it before doing anything.
- **Local-first by default:** feature extraction is always on-device. There is no
  "send the whole page" mode in the current build; the legacy raw-HTML path exists
  only as a server-side fallback for older clients and is not used by this
  extension.
- **Minimize identifiers:** Strict mode drops the URL path and query.

## Data minimization checklist (for maintainers)

- [x] Feature extraction runs client-side; raw HTML is not transmitted.
- [x] Strict mode strips URL path + query.
- [x] Server stores only verdict metadata, not page content or features.
- [x] User-facing on/off toggle and privacy-mode selector.
- [ ] *Stretch:* fully on-device inference (ship the model as ONNX) so even the
      feature vector stays local — see `BUSINESS.md` / roadmap.

## Contact

Privacy questions or requests: file an issue on the
[repository](https://github.com/Garv767/Phishing-Sentinel/issues).
