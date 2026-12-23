# 🛡️ Phishing Sentinel

<div align="center">

[![Live Demo](https://img.shields.io/badge/Live%20Demo-phishing--sentinel.netlify.app-38bdf8?style=for-the-badge&logo=netlify&logoColor=white)](https://phishing-sentinel.netlify.app/)
[![ML Service](https://img.shields.io/badge/ML%20Service-Render-22c55e?style=for-the-badge&logo=render&logoColor=white)](https://phishing-sentinel-ml-service.onrender.com)
[![Go API](https://img.shields.io/badge/Go%20API-Deploy%20Pending-f59e0b?style=for-the-badge&logo=go&logoColor=white)](#)
[![Chrome Extension](https://img.shields.io/badge/Chrome%20Extension-Web%20Store%20Pending-ef4444?style=for-the-badge&logo=googlechrome&logoColor=white)](#)

</div>

> Real-time, intent-based zero-day phishing detection powered by a hybrid ML ensemble and a distributed microservices architecture.


Phishing Sentinel protects users from sophisticated phishing attacks by analyzing the **structural DNA** of a webpage (DOM) and its **lexical identity** (URL) simultaneously — catching malicious pages before they're ever reported to a blocklist.

---

## ✨ Features

- **Hybrid Detection Engine** — Two specialized models analyze both URL lexical patterns (41 features) and DOM structural intent in parallel, delivering a fused confidence score.
- **Zero-Day Readiness** — Detects malicious intent from page structure and URL entropy alone, even for freshly registered domains with no prior threat history.
- **Tiered Threat Levels** — Rather than binary block/allow decisions, the system returns a probabilistic confidence score mapped to Green / Yellow / Red alert tiers.
- **Real-Time Observation Log** — A live React dashboard polls the Go backend to surface active threats, scan history, and per-user security statistics.
- **Context-Isolated Sessions** — JWT-authenticated API ensures every user sees only their own scan history and statistics.
- **Cross-Context Token Sync** — The dashboard pushes auth tokens to the Chrome Extension via `externally_connectable`, enabling seamless single-login across both surfaces.
- **Edge-First Privacy** — The extension extracts a 16-value numeric feature vector **on your device**; the raw page HTML never leaves the browser. A **Strict mode** reduces the transmitted URL to its origin. See [`PRIVACY.md`](PRIVACY.md).
- **Interactive Demo** — Unauthenticated visitors can simulate a full phishing interception and view mock analytics without creating an account.

---

## 🏗️ Architecture

Phishing Sentinel is structured as a monorepo of four decoupled layers:

```
phishing-sentinel/
├── api/                    # Go/Gin API Gateway
│   ├── cmd/
│   │   ├── main.go         # Server entry point, routing, middleware
│   │   └── types.go        # Request/response structs & ML service client
│   └── internal/
│       ├── db.go           # GORM + Supabase PostgreSQL initialization
│       └── model.go        # User and ScanLog data models
├── dashboard/              # React/Vite Web Dashboard
│   └── src/
│       ├── components/
│       │   └── Demo/       # Interactive demo (no login required)
│       ├── pages/
│       │   ├── Dashboard/  # Threat log & statistics view
│       │   └── Login/      # Auth + token sync to extension
├── extension/              # Manifest V3 Chrome Extension
│   └── src/
│       ├── background/     # Service worker (PNA/CORS-safe request handling)
│       ├── content/        # DOM scraping & metadata extraction
│       └── popup/          # Extension UI
└── ml-service/             # Python/FastAPI Inference Engine
    ├── src/
    │   ├── main.py         # FastAPI server & /analyze endpoint
    │   ├── preprocess.py   # 16-feature extraction pipeline
    │   └── train.py        # Model training script
    ├── models/             # Serialized .pkl model & scaler artifacts
    └── datasets/           # Training data sources
```

### Request Flow

```
Browser Tab
    │
    ▼
Chrome Extension (Content Script)
  → Extracts the 16-feature vector LOCALLY (features.js)
  → Sends only features + URL (raw HTML never leaves the device)
    │
    ▼
Go API Gateway :8080  (/api/analyze)
  → Validates JWT
  → Forwards features to ML service
  → Persists result to Supabase
  → Returns verdict to extension
    │
    ▼
Python FastAPI ML Service :8000  (/analyze)
  → Uses client features directly (or preprocess.py as a legacy fallback)
  → Inference via Balanced Random Forest
  → Returns { verdict, phishing_probability, analyzed_features }
    │
    ▼
React Dashboard
  → Polls /api/logs & /api/stats
  → Renders live threat feed and trust score
```

---

## 🧠 ML Pipeline

### Model

A **Balanced Random Forest Classifier** (`n_estimators=100`, `class_weight='balanced'`) trained on a labeled dataset of 79,760 websites.

```
Accuracy : 94.58%
Precision: 0.94 (phishing) / 0.95 (legitimate)
Recall   : 0.92 (phishing) / 0.96 (legitimate)
F1-Score : 0.93 (phishing) / 0.96 (legitimate)
```

`class_weight='balanced'` ensures the minority phishing class receives proportionally higher loss weighting, reducing false negatives — the more dangerous failure mode for a security tool.

### Feature Set (16 Features via `preprocess.py`)

These are the exact 16 features extracted and fed to the model, in training order
(see `feature_order` in `ml-service/src/main.py`).

**Lexical / URL Features (9)**
| Feature | Description |
|---|---|
| `url_length` | Total character length of the URL |
| `has_ip` | Flags a raw IP address used in place of a hostname |
| `has_at_symbol` | Presence of an `@` in the URL (credential obfuscation) |
| `num_hyphens` | Count of `-` characters in the URL |
| `num_subdomains` | Number of subdomain levels beyond the registrable domain |
| `url_entropy` | Shannon entropy of the URL string |
| `num_digits` | Count of digit characters in the URL |
| `num_parameters` | Number of query-string parameters |
| `has_sensitive_words` | Presence of terms like `login`, `verify`, `secure`, `account`, `bank` |

**Structural / DOM Intent Features (7)**
| Feature | Description |
|---|---|
| `has_password_field` | Whether the page contains an `<input type="password">` |
| `has_hidden_iframe` | Whether a `display:none` / `visibility:hidden` iframe is present |
| `suspicious_form_action` | A form `action` submitting to a third-party host |
| `script_to_content_ratio` | Ratio of `<script>` byte length to visible text length |
| `external_link_ratio` | Ratio of links pointing outside the page's own domain |
| `empty_links_ratio` | Ratio of `href="#"` or `javascript:` anchors |
| `num_input_fields` | Total number of `<input>` elements |

---

## 🎬 Interactive Demo

The dashboard includes a no-login demo mode accessible directly from the Login page. It walks visitors through a complete phishing interception simulation.

**Demo flow:**
1. Visitor clicks **"Try the Demo"** on the Login page.
2. A simulated browser viewport renders a fake phishing page (spoofed PayPal login).
3. After a 2-second scan animation, the **Sentinel blocking overlay** appears — identical to what the Chrome Extension renders in a real browser.
4. Dismissing the overlay reveals a mock analytics dashboard populated with realistic scan history and threat statistics.
5. A CTA at the bottom prompts the visitor to create an account.

**Mounting the demo in `Login.jsx`:**

```jsx
import { useState } from "react";
import Demo from "../../components/Demo/Demo";

export default function Login() {
  const [showDemo, setShowDemo] = useState(false);

  return (
    <>
      {showDemo && <Demo onClose={() => setShowDemo(false)} />}

      {/* your existing login form ... */}

      <button onClick={() => setShowDemo(true)}>
        Try the Demo — no account needed
      </button>
    </>
  );
}
```

The `Demo` component is self-contained and manages its own state. It renders as a fixed full-screen modal and accepts a single `onClose` prop.

---

## 📡 API Reference

| Method | Endpoint | Auth | Description |
|---|---|---|---|
| `POST` | `/register` | No | Create a new user account |
| `POST` | `/login` | No | Authenticate and receive a JWT |
| `GET` | `/health` | No | Service health check |
| `POST` | `/api/analyze` | JWT | Submit URL + features (or DOM) for ML analysis |
| `GET` | `/api/stats` | JWT | Fetch per-user scan statistics |
| `GET` | `/api/logs` | JWT | Fetch scan history (newest first) |
| `POST` | `/api/keys` | JWT | Create an API key (plaintext returned once) |
| `GET` | `/api/keys` | JWT | List your API keys |
| `DELETE` | `/api/keys/:id` | JWT | Revoke an API key |
| `POST` | `/v1/analyze` | API key | Public programmatic analysis (`X-API-Key`, rate-limited per tier) |

> The `/v1` API and its tiers are described in [`BUSINESS.md`](BUSINESS.md).
> Authenticate with `X-API-Key`; exceeding your tier's rate limit returns `429`
> with a `Retry-After` header.

### Example: `POST /api/analyze`

**Request** (privacy-preserving: client-extracted features)
```json
{
  "url": "https://secure-login.paypa1.com/verify",
  "features": {
    "url_length": 41, "has_ip": 0, "has_at_symbol": 0, "num_hyphens": 1,
    "num_subdomains": 1, "url_entropy": 4.1, "num_digits": 1, "num_parameters": 0,
    "has_sensitive_words": 1, "has_password_field": 1, "has_hidden_iframe": 0,
    "suspicious_form_action": 1, "script_to_content_ratio": 0.4,
    "external_link_ratio": 0.6, "empty_links_ratio": 0.2, "num_input_fields": 2
  },
  "metadata": { "privacy_mode": "standard" }
}
```

> Legacy clients may instead send `"dom_content": "<html>...</html>"`, in which
> case the ML service extracts the features server-side. New clients send
> `features` and the raw HTML never leaves the browser.

**Response**
```json
{
  "is_spoof": true,
  "confidence_score": 94.0,
  "threat_level": "High",
  "detected_anomalies": [
    "Sensitive keywords in URL (login/verify/secure)",
    "Password field present on page",
    "Form submits to a cross-domain host"
  ]
}
```

> `confidence_score` is a **percentage (0–100)**. `threat_level` is `Low` /
> `Medium` / `High`, derived from the score (`<40` / `<70` / `>=70`).
> `detected_anomalies` lists the specific signals that drove the verdict.

---

## 🚀 Local Setup

### Prerequisites

| Tool | Version |
|---|---|
| Go | 1.21+ |
| Python | 3.10+ |
| Node.js | 18+ |
| Supabase project | (for PostgreSQL) |

---

### 1. ML Service

```bash
cd ml-service
python -m venv venv
source venv/bin/activate      # Windows: venv\Scripts\activate
pip install -r requirements.txt
python src/main.py
# Listening on http://localhost:8000
```

---

### 2. API Gateway

Create `api/.env`:
```env
DATABASE_URI="host=<supabase-host> user=postgres.<project-id> password=<password> dbname=postgres port=5432 sslmode=require"
JWT_SECRET="your-secure-secret"
```

```bash
cd api
go mod tidy
go run cmd/main.go
# Listening on http://localhost:8080
```

---

### 3. Dashboard

Create `dashboard/.env`:
```env
VITE_API_URL="http://localhost:8080"
```

```bash
cd dashboard
npm install
npm run dev
```

---

### 4. Chrome Extension

1. Navigate to `chrome://extensions/` in Chrome.
2. Enable **Developer Mode** (top-right toggle).
3. Click **Load unpacked** and select the `extension/` directory.
4. Copy the generated **Extension ID** and paste it into `Login.jsx` to enable cross-context token sync.

---

### Retraining the Model

`train.py` reads an extracted-features CSV (a `label` column plus the 16 feature
columns) and writes a serialized classifier. Defaults are repo-relative, so from
the `ml-service` directory:

```bash
cd ml-service
python src/train.py
# or with explicit paths:
python src/train.py --features extracted_features_v2.csv --out models/phishing_sentinel_model_v2.pkl
```

Output artifact (default): `ml-service/models/phishing_sentinel_model_v2.pkl` — the
serialized Balanced Random Forest classifier loaded by the FastAPI service.

---

## 🔒 Security Notes

- Passwords are hashed with **bcrypt** before storage. Any legacy plaintext rows
  are transparently verified once on next login and upgraded to a hash in place.
- No default admin account is baked into the binary. To seed one, set
  `SEED_ADMIN_EMAIL` and `SEED_ADMIN_PASSWORD` (the password is hashed before storage).
- CORS is restricted to an allowlist via `ALLOWED_ORIGINS` (comma-separated).
  Chrome extension origins (`chrome-extension://…`) are always permitted so the
  extension can reach the gateway.
- The ML service is not directly exposed; all external traffic routes through the authenticated Go gateway.
- JWT tokens expire after 24 hours and are validated on every protected route.

See [`PRIVACY.md`](PRIVACY.md) for what page data leaves the browser and how to
keep analysis local.

---

## 🛠️ Tech Stack

| Layer | Technology |
|---|---|
| API Gateway | Go, Gin, GORM, golang-jwt |
| Database | Supabase (PostgreSQL) |
| ML Service | Python, FastAPI, scikit-learn, pandas |
| Dashboard | React, Vite, Tailwind CSS |
| Extension | Vanilla JS, Manifest V3 |

---

## 📜 License

MIT License. See `LICENSE` for details.
