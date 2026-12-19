# Unchanged Defer native replay

Go 1.26.3 and Go-free Rust 1.93.1 debug/release ran the unchanged lesson and a renamed/raw-byte control. The verifier checks complete output, permissions and file bytes for full, genuinely partial, and zero-byte constrained writes. The Rust path ignores the actual failed write like Go and still runs the deferred close once. Native-only private synthetic sentinels exercise no-clobber behavior. Seven valid Go witnesses refuse atomically. The unchanged Temporary Files suite still passes with this compiler.

This is a closed one-owner deferred-close proof, not general defer or panic unwinding. MSRV/host: the pinned Go and Rust toolchains on Linux x86-64, writable stdout/stderr, private synthetic TMPDIR as documented. No injected actual close failure was tested.

Compiler source f5451719086f12ebf5feceeb083f8a1ba722f8a6 (tree 3b2ba871c111963f9c79f87836aa46983e6f9759). See receipts for compiler digest and results.
