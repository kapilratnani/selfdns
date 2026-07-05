# ADR-0003: Monorepo with Go CLI + Native Android

**Date:** 2026-07-05
**Status:** Accepted

## Context

The project has three deliverables:
1. Go CLI (desktop server + client) — Linux, macOS, Windows
2. Android app (native Kotlin) — client only, VpnService-based
3. Shared concepts (Store interface, Entry format)

Repo structure options:
- **Separate repos** — `selfdns-cli`, `selfdns-android`, `selfdns-ios` (future). Independent releases, separate CI, separate versioning.
- **Monorepo** — Single repo, shared tooling, shared version, shared docs.

## Decision

Use a **monorepo** at `github.com/kapilratnani/selfdns` with structure:

```
selfdns/
├── cmd/selfdns/          # Go CLI entrypoint
├── pkg/store/            # Go storage interface
│   └── drive/            # Google Drive implementation
├── mobile/android/       # Android app (Kotlin + Gradle)
└── docs/adr/             # Architecture decisions
```

Rationale:
- **Single source of truth** — The `Entry` schema, `Store` interface, and config format are defined once. No drift between CLI and Android.
- **Atomic changes** — A schema change (e.g., adding `version` to Entry) is one commit, one PR, one review.
- **Simpler CI** — One pipeline, one test run. Shared linting, formatting, release tagging.
- **Easier onboarding** — Clone once, understand everything.
- **No version sync hell** — CLI v1.2.0 always works with Android v1.2.0 because they're the same commit.

## Consequences

**Positive:**
- Shared docs, ADRs, and domain language (CONTEXT.md).
- Android app can import Go types via generated bindings if needed (not planned for v1).
- Single release tag (`v1.0.0`) covers all components.

**Negative:**
- Android build (Gradle) and Go build are different toolchains. CI needs both.
- Binary size: Go binaries are small; Android APK includes its own dependencies.
- No independent versioning — a CLI bug fix forces an Android rebuild (mitigated by trunk-based development).

**Noted constraints:**
- Android app uses native Play Services Drive SDK (not gomobile) per design decision. The `Store` interface is reimplemented in Kotlin, not shared via binary.
- This is acceptable for v1. If logic divergence becomes painful, we can re-evaluate gomobile or shared WASM.

**Future work:**
- If iOS is added, it goes to `mobile/ios/` (Swift).
- Backend implementations stay in `pkg/store/` for Go; mobile platforms implement their own.