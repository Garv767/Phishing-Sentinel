# 💼 Phishing Sentinel — Productization Notes

How the detector could be packaged into a product. Everything here maps to code
that exists in this repo or is a concrete, buildable next step. **No customer
counts, revenue figures, or endorsements are claimed** — add those only when real.

---

## Positioning

**Real-time, privacy-first phishing detection you can embed anywhere.** Sentinel
classifies pages from structural + lexical signals, so it catches freshly-minted
phishing sites that blocklists haven't seen yet — and because analysis runs
on-device (see [`PRIVACY.md`](PRIVACY.md)), it's a fit for privacy-sensitive
buyers (finance, healthcare, education).

Three surfaces, one engine:
1. **Consumer extension** — the Chrome extension, for individuals.
2. **Developer API** — `POST /v1/analyze`, for apps that want phishing checks.
3. **Team/Enterprise** — org dashboard, reporting, and a "scanned-by-Sentinel"
   trust badge.

---

## Tiers

| | **Free** | **Pro** | **Team / Enterprise** |
|---|---|---|---|
| Price | $0 | self-serve monthly | contact sales |
| Chrome extension | ✓ | ✓ | ✓ (managed deploy) |
| API access (`/v1/analyze`) | ✓ | ✓ | ✓ |
| Rate limit | **30 req/min** | **600 req/min** | **6,000 req/min** |
| Scan history | personal | personal | org-wide |
| Reporting | — | CSV export | dashboards + scheduled reports |
| SSO / SAML | — | — | ✓ |
| Audit log | — | — | ✓ |
| Trust/certification badge | — | — | ✓ |
| Support | community | email | SLA |

> The rate limits above are **enforced in code today** — see `tierLimits` in
> [`api/cmd/apikey.go`](api/cmd/apikey.go). New keys default to the Free tier;
> tier upgrades are a billing/admin action (not self-selectable via the API).

---

## API-as-a-Service (built in this repo)

The public programmatic API is live in the gateway:

- **Auth:** `X-API-Key` header. Keys are created per-user, SHA-256 hashed at rest,
  and shown in plaintext exactly once at creation.
- **Endpoint:** `POST /v1/analyze` — same request/response contract as the
  authenticated `/api/analyze` (send `features` or legacy `dom_content`).
- **Rate limiting:** token-bucket per key, per-tier (see table above). Returns
  `429` with a `Retry-After` header when exceeded.
- **Key management (dashboard, JWT-auth):**
  - `POST /api/keys` → create a key (returns the plaintext key once)
  - `GET /api/keys` → list keys (hashes never exposed)
  - `DELETE /api/keys/:id` → revoke a key

### Example

```bash
curl -X POST https://<api-host>/v1/analyze \
  -H "X-API-Key: ps_live_xxxxxxxx..." \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com","features":{ ...16 features... }}'
```

### Buildable next steps
- **Usage metering & billing:** the `last_used_at` column exists; add a
  per-request usage counter (or emit events) and wire Stripe metered billing.
- **Shared rate-limit store:** the current limiter is in-memory (fine for a single
  instance). Move to Redis for multi-instance / horizontal scaling.
- **Per-tier burst/quotas:** extend `tierLimits` to monthly quotas, not just rate.

---

## Team / Enterprise reporting

`ScanLog` already records every scan (URL, verdict, score, tier, timestamp).
To turn that into org reporting:

- Add an `Org` model and `User.OrgID`; scope `/api/stats` and `/api/logs` to the
  org for admins (a few GORM `Where` clauses).
- Aggregations to expose: threats blocked over time, top targeted brands/domains,
  most-at-risk users, scan volume per API key.
- **Scheduled reports:** weekly email/CSV summary (reuse the stats queries).
- **Audit log:** append-only table of admin actions (key create/revoke, settings).

## B2B "Verified by Sentinel" certification badge

(From `todo.txt`: *"business model — b2b certification"*.) A site owner runs their
own pages through Sentinel; if clean, they embed a signed badge:

- Endpoint issues a short-lived, signed attestation for a domain that passed.
- Badge is an `<img>`/script that verifies the attestation against the API.
- Revocable if a later scan flags the domain. This is a recurring-revenue,
  trust-signal product distinct from the detection API.

---

## Landing page

The dashboard already ships an **interactive, no-login demo**
([`dashboard/src/components/Demo/Demo.jsx`](dashboard/src/components/Demo/Demo.jsx))
— a complete phishing-interception walkthrough. A landing page can reuse it:

- **Hero:** "Catch phishing before the blocklists do." CTA → the existing demo.
- **How it works:** the 3-step flow (on-device extraction → ML verdict → block).
- **Privacy:** lead with on-device analysis (link `PRIVACY.md`) — a real
  differentiator, not a slogan.
- **Pricing:** render the tier table above; "Start free" wires to `/register`,
  "Get API key" wires to `POST /api/keys`.

Keep all copy claim-free until there are real numbers to show.

---

## Honesty guardrails

- No invented metrics, logos, testimonials, or "trusted by" counts.
- The 94.58% accuracy figure is from the model's own held-out test set
  (`train.py` output) — label it as such, not as field performance.
- Don't imply SOC 2 / ISO / GDPR certification until actually obtained.
