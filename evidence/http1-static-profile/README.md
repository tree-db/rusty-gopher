# Opt-in native HTTP/1 replay

The [locked profile](../../.github/workflows/http1-static-profile.yml) compiles the original Go by Example static HTTP handlers to native Rust. It is not the default translator path or general net/http support. The original wildcard program is built but not started; tests run the actual emitted registration and handlers on loopback only.

See the [32-case exact generated crate and provenance](recorded/50572156069/), including raw HEAD suffix, supported body-free Expect, Host, and transfer framing controls. The [eight-case archive](recorded/50570580864/) is historical. Scope is the bounded body-free profile: no claim for general parser reason phrases/framing, bodyful Expect, HTTP/2, CONNECT, or upgrade.
