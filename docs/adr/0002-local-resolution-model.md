# ADR-0002: Local Resolution Model (Model B)

**Date:** 2026-07-05
**Status:** Accepted

## Context

How do remote devices resolve `home.selfdns` to the current public IP?

Three models considered:
- **Model A (Full DNS):** Run a public DNS server on a VPS. Server registers IP; client queries the DNS server. Requires public infrastructure (VPS + domain).
- **Model B (Local Resolution):** No public DNS server. Client reads the storage backend directly, updates local resolution (`/etc/hosts` on desktop, VpnService on Android). Zero infrastructure.
- **Model C (DNS-over-HTTPS API):** Server publishes IP to a small HTTP API. Client calls `https://api.selfdns.example.com/ip`. Still needs a public server.

## Decision

Use **Model B — Local Resolution**.

Rationale:
- **Zero infrastructure** — No VPS, no domain, no TLS certificates, no public server to maintain. Pure peer-to-peer via Google Drive.
- **User-owned** — The user controls the entire chain. No external dependencies beyond Drive.
- **Works behind NAT** — The server runs inside the home network; the client runs anywhere. NAT traversal is handled by the user's SSH/VPN tooling, not the DNS layer.
- **Simplicity** — `/etc/hosts` is universally supported. Android VpnService provides system-wide DNS without root.
- **Cost** — $0 ongoing cost.

## Consequences

**Positive:**
- No server bills, no domain renewals, no SSL cert management.
- Works with any SSH/VPN/RDP client that respects `/etc/hosts`.
- Failure domain is limited: if Drive is down, resolution uses stale IP (eventual consistency).

**Negative:**
- Requires the client to run a daemon (background process).
- `/etc/hosts` requires sudo/admin on desktop.
- Android VpnService shows a persistent VPN notification.
- No TTL-based cache invalidation — we poll every 60s.

**Rejected alternatives:**
- **Model A:** Adds $5-10/month VPS cost, domain management, server hardening.
- **Model C:** Still needs a public server; DoH API is just a thin wrapper over Model B's storage read.

**Future work:**
- If user demand grows for "true DNS" (e.g., for devices that can't run daemons), Model A can be an optional add-on.