# Deployment Blocker — Free-Tier PaaS Card Verification (Stage-13B)

**Status: the Render + Neon free-tier deployment path (Stage-13) is
BLOCKED at account creation.** Application code is complete and verified;
only hosting is unobtainable right now.

> Authority note: Stage-13 locked decisions prohibited nginx / self-hosted
> VMs for the *first* deployment. With every no-card PaaS option exhausted
> (documented below), this blocker report — per explicit instruction —
> supersedes that restriction and sanctions the self-hosted VM path
> (`deploy/`) and the Cloudflare Tunnel demo workaround. No application
> code changed.

## 1. The wall

Render's signup requires **credit-card verification for free-tier
services** (anti-abuse). Sleone's card is a **Verve** card, which
international processors (Stripe/Adyen-backed checks) do not accept —
verification fails before any service can be created. Neon itself needs
no card, but without backend hosting it cannot serve traffic, so the
combined Stage-13 path fails as a whole.

## 2. Platforms tried

| Platform | Result | Why |
|---|---|---|
| **Render** (Stage-13 pick) | ❌ Blocked | Credit-card verification mandatory for free web services; Verve not accepted |
| **Fly.io** | ❌ Not usable | Requires card/PayPal for new orgs; free allowance no longer anonymous-friendly |
| **Koyeb** | ❌ Not usable | Free instance tier requires card verification at signup |
| **Railway** | ❌ Not usable | $5 trial credit one-time; ongoing use requires a paid plan + card |
| **Oracle Cloud free tier / Kaggle / etc.** | ❌ Prohibited (Stage-13) | Non-persistent or unsuitable hosting; explicitly excluded by the stage contract |

Not attempted (per instruction: do not sign up for more services): AWS
free tier, GCP trial, Azure trial, Vercel/Netlify (Node-only — cannot host
the Go backend), Heroku (no free tier).

## 3. Paths forward

### 3.1 Virtual card (unblocks the Stage-13 plan as written)
Obtain a USD virtual card that international processors accept (e.g. a
dollar card from a provider supporting Naira funding, or any bank-issued
virtual card). Use it ONLY to pass Render's verification — free tier
charges $0. Then follow `docs/DEPLOYMENT.md` exactly as written
(§3 Neon → §4–5 DB → §6–7 services → §10 checklist). Nothing else changes.

### 3.2 Generic Linux VM (no card, no PaaS) — READY NOW
Any Ubuntu VM you can SSH into (a $5 VPS, a home server, an office box)
runs the whole stack via `deploy/setup.sh`:

```bash
sudo ./deploy/setup.sh --seed --domain your.domain
```

Full walkthrough: **`deploy/README.md`**. No cold starts (always warm),
same env var reference (`docs/DEPLOYMENT.md` §8), systemd services,
nginx reverse proxy, certbot TLS.

### 3.3 Cloudflare Tunnel — live demo during a call (no VM needed)
For a screen-share demo, expose the **local dev stack** through a public
HTTPS URL in ~5 minutes. Nothing is deployed; your machine serves.

1. Create a free Cloudflare account; install the daemon:
   `winget install Cloudflare.cloudflared` (or download cloudflared.exe).
2. Start the local stack (repo root, two terminals):
   ```bash
   go run ./cmd/server            # backend :8080
   cd frontend && npm run dev     # frontend :4321
   ```
3. Expose the frontend (API is proxied by the dev setup or run a second
   tunnel for :8080 and set PUBLIC_API_URL accordingly):
   ```bash
   cloudflared tunnel --url http://localhost:4321
   ```
4. cloudflared prints a public URL like
   `https://random-name.trycloudflare.com` — share it on the call. URL is
   temporary (dies when the tunnel stops); no account or card needed for
   quick tunnels.

Limitations: local machine must stay on; cold on first request like any
dev server; trycloudflare URLs are ephemeral and rate-limited. Fine for
demos, not for "always-on" status.

## 4. Decision required (from Sleone)

1. Can a virtual card be obtained? → resume Stage-13 as written.
2. Is a VM available (any provider / existing hardware)? → `deploy/setup.sh`.
3. Neither, but a demo is needed now? → Cloudflare Tunnel (§3.3).

Until one is chosen, the project's "Live Demo" status is honestly
**blocked on hosting**, not on software. See `deploy/README.md` and
`docs/DEPLOYMENT.md` for the two ready-to-run procedures.
