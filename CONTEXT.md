# selfdns — Ubiquitous Language Glossary

This glossary defines the canonical terms for the selfdns project. All code, documentation, and communication should use these terms precisely.

---

## Core Entities

**selfdns** — The project name. A user-owned dynamic DNS system where storage is user-provided (Google Drive v1, extensible to WebDAV, S3, etc.).

**Entry** — The JSON payload stored in the backend file representing a single hostname → IP mapping.
```json
{
  "version": 1,
  "ip": "203.0.113.42",
  "hostname": "home.selfdns",
  "updatedAt": "2026-07-05T12:00:00Z"
}
```

**Storage Backend** — An implementation of the `Store` interface. v1 provides Google Drive; future backends include WebDAV, S3, etc.

**Store** — The Go interface defining storage operations:
```go
type Store interface {
    ReadAll(ctx context.Context) ([]*Entry, error)
    FindByHostname(ctx context.Context, hostname string) (*Entry, error)
    Write(ctx context.Context, e *Entry) error
    Name() string
    Close() error
}
```

---

## Components

**Server** (Publisher) — The `selfdns server` daemon. Runs on a device inside the target network (e.g., home server). Polls the public IP, writes the `Entry` to the configured storage backend when the IP changes.

**Client** (Resolver) — The `selfdns client` daemon. Runs on remote devices (laptops, phones). Polls the storage backend, reads the `Entry`, and applies the IP-to-hostname mapping locally:
- Linux/macOS/Windows: updates `/etc/hosts`
- Android: intercepts DNS via `VpnService` and responds with the cached IP

**CLI** — The unified binary with subcommands:
- `selfdns auth` — OAuth setup
- `selfdns server` — publisher daemon
- `selfdns client` — resolver daemon
- `selfdns resolve` — one-shot lookup
- `selfdns refresh` — force IP recheck

---

## Infrastructure

**Google Drive Backend** — The v1 storage backend. Uses the user's own Google Drive via OAuth 2.0. The user creates a JSON file (default name: `selfdns.json`) in their Drive. Both Server and Client reference it by its `file_id`.

**File ID** — The opaque Google Drive file identifier (e.g., `1abc123...`). Used to locate the `Entry` file. User-chosen filename; ID is the canonical reference.

**OAuth Token** — The refresh token obtained during `selfdns auth`. Stored at `~/.config/selfdns/token.json` with `0600` permissions. Android uses Play Services for independent token management.

**Hostname** — The DNS name being resolved (e.g., `home.selfdns`). Configured in the `Entry` and the user's config. Default: `home.selfdns`.

---

## Android-Specific

**VpnService** — Android system service used by the mobile client to intercept DNS queries. Runs in split-tunneling mode: only DNS for the configured hostname is answered locally; all other traffic passes through.

**Drive Picker** — Native Android UI for selecting the Google Drive file containing the `Entry`. Avoids manual file ID entry.

---

## Operational

**Poll Interval** — How often the Server checks the public IP and the Client reads the backend. Default: 60 seconds.

**Exponential Backoff** — On Failure Policy** — On backend failures (Drive unreachable, quota exceeded, auth expired), the daemon doubles the poll interval up to a maximum (e.g., 30 min), then resets on success.

**Last-Write-Wins** — Concurrency model for the Drive file. A single Server writes periodically; concurrent writes are rare and the last write wins. No locking or versioning needed for v1.

---

## Explicitly NOT in v1

- iOS support
- Multiple hostnames per Entry
- Multiple backends (Drive only)
- Homebrew tap (GitHub Releases only)
- Central OAuth client ID (user provides their own)