# ADR-0001: Google Drive as Storage Backend for IP Resolution

**Date:** 2026-07-05
**Status:** Accepted

## Context

We need a highly available, user-owned storage mechanism to hold the current public IP address for dynamic DNS resolution. The user must control the storage, not us.

Options considered:
1. **Google Drive** — User's own Drive, file is user-owned, high availability, familiar OAuth flow.
2. **Self-hosted HTTP endpoint** — User runs a server, stores IP in a file/DB. Adds infrastructure burden.
3. **DNS provider API** (Cloudflare, Route53, etc.) — User manages DNS records. Requires domain ownership and provider-specific API keys.
4. **S3 / WebDAV / other cloud storage** — Similar to Drive but less universally available.

## Decision

Use **Google Drive** as the v1 storage backend. The user creates a JSON file in their Drive, and the `selfdns` server/client read/write it via OAuth 2.0.

Rationale:
- **Zero infrastructure** — No servers to run, no domains to buy, no DNS provider accounts.
- **User-owned** — File lives in the user's Google account. They can revoke access, delete the file, or move it at any time.
- **High availability** — Google Drive SLA is excellent; no single point of failure we operate.
- **Universal access** — Almost every user has a Google account; OAuth is well-understood.
- **Extensible** — The `Store` interface allows adding WebDAV, S3, etc. later without changing the core logic.

## Consequences

**Positive:**
- No server costs, no VPS, no domain registration required.
- User retains full control over their data.
- Simple mental model: "it's just a file in my Drive."

**Negative:**
- Requires a Google account (mitigated by v1 scope).
- OAuth setup is a one-time friction point.
- Drive API quota limits (generous for personal use; 1B queries/day).
- No native push notifications — polling required (60s interval is acceptable).

**Future work:**
- Add WebDAV backend for self-hosted file servers.
- Add S3 backend for AWS users.
- Implement file creation on first `selfdns auth` run.