# Opt-in native HTTP/1 replay

The [locked profile](../../.github/workflows/http1-static-profile.yml) compiles the original Go by Example static HTTP handlers to native Rust. It is not the default translator path or general net/http support. The original wildcard program is built but not started; tests run the actual emitted registration and handlers on loopback only.

See the [37-case generated crate and provenance](recorded/50573672308/), including raw HEAD suffix, body-free Expect and Host, OPTIONS *, and transfer framing. Three more responses exercise the real production loop over concurrent and reused loopback connections. The [32-case archive](recorded/50572156069/) and [eight-case archive](recorded/50570580864/) are earlier checkpoints.

Scope is the bounded body-free profile, not general parser equivalence. For malformed Host on a HEAD request, the adapter rejects and closes without emitting a body; it deliberately does not reproduce Go's raw pre-handler parser diagnostic bytes. Valid handler HEAD responses are separately verified to emit no payload. No claim for arbitrary parser reason phrases/framing, bodyful Expect, HTTP/2, CONNECT, or upgrade.
