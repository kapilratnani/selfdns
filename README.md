# selfdns

A user-owned dynamic DNS system where storage is user-provided (Google Drive v1).

## Quickstart

```bash
# 1. Create OAuth credentials in Google Cloud Console
# 2. Install selfdns
# 3. Authenticate
selfdns auth

# 4. Run server on home device (publishes IP)
selfdns server

# 5. Run client on remote devices (resolves hostname)
selfdns client
```

## Commands

- `selfdns auth` — OAuth setup, creates Drive file
- `selfdns server` — Publisher daemon (runs on home network)
- `selfdns client` — Resolver daemon (runs on remote devices)
- `selfdns resolve` — One-shot lookup
- `selfdns refresh` — Force IP recheck

## How it works

1. **Server** polls public IP, writes to Google Drive file when IP changes
2. **Client** polls Google Drive, updates local `/etc/hosts` (desktop) or intercepts DNS via VpnService (Android)
3. Zero infrastructure — no VPS, no domain, no public DNS server

## Documentation

- [User Guide](docs/user-guide.md)
- [Android Guide](docs/android-guide.md)
- [Troubleshooting](docs/troubleshooting.md)

## License

MIT