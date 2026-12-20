# Closed TCP line/ack server

The [unchanged TCP Server lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/tcp-server/tcp-server.go) used to refuse stock `log`. The compiler now translates this exact program into a standalone Rust counterpart. The original program retains its wildcard `:8090` listener. The historical qualifier compiles it without running it, and exercises a separate address-only loopback fixture. An independent original-runtime qualifier below keeps the original program unchanged and starts it only in a verified private namespace that contains just loopback.

The lowering authenticates the stock TCP listener, accepts one owned connection per worker, reads through the original delimiter using Go's 4 KiB default read-ahead, then applies the existing pinned Go Unicode uppercase/whitespace adapters and writes a single formatted reply. Deferred close, EOF-without-delimiter, and the checked log/failure branches retain their order. The exact `[]byte` conversion has a contents-only certificate specifically for the checked connection Write. It is not general `net`, goroutine scheduling, HTTP, or a throughput result. Workers in this native subset use threads, and the wildcard listener profile is Linux GNU x86-64 with supported dual-stack behavior, or IPv4 fallback if IPv6 is unavailable. No external connections are exercised.

## Exact local qualification

    python3 -I -B scripts/verify/verify-gbe-tcp-line.py OLD_GO2RUST NEW_GO2RUST PINNED_GOBYEXAMPLE FRESH

On the verified compiler inputs of [merged #336](https://github.com/tree-db/rusty-gopher/commit/6cd40cad25424562a08d3293592cb5f366bd9e41), Go 1.26.3 and Go-free Rust 1.93.1 debug/release built the original wildcard source. Neither wildcard binary was launched. The address-only loopback variant matched Go across **8 live cases in each Rust profile** (including Unicode, malformed bytes, 16 KiB lines, split sends, EOF, and overlapping clients). The occupied-port check matched exit status and log after accounting for wall-clock timestamps. Four valid-Go out-of-scope variants refused. Go vet and the 39 compiler test roots passed. All processes in the local replay were time-bounded and stopped by the harness.

The full frozen default cohort went **78/85 → 79/85** with TCP Server the sole newly emitted lesson and all 78 pre-existing generated crate directories byte-identical. This standalone measurement does not include independent Spawning or JSON proposals and does not claim that all 79 have runtime parity. The [complete original Rust Cargo tree](../../generated/gbe-tcp-line/README.md) is archived and the verifier compares it with fresh compiler output. [Reproduction records](../../evidence/gbe-tcp-line/6cd40ca/observations.json), [log](../../evidence/gbe-tcp-line/6cd40ca/replay.log) and [cohort](../../evidence/gbe-tcp-line/6cd40ca/cohort.json).

### Socket diagnostic compatibility

Read and write diagnostics use the peer returned by accept and the accepted connection’s local address captured at that time. If the local address is unavailable, the log prints the peer without an arrow. Read and write diagnostics render an IPv4-mapped address as dotted IPv4, just like stock Go. Other IPv6 addresses retain brackets, and a nonzero Linux scope uses the interface name if available or the numeric index otherwise. Interface names are kept as bytes. The verifier includes pure address cases with injected interface names and fallback results. The historical address-only fixture remains IPv4 loopback; it does not run the unchanged wildcard listener, a live scoped IPv6 connection, or an interface-renaming test. The separate original-runtime qualifier below uses IPv4 loopback within the unmodified wildcard listener.

Listener setup keeps the actual step on each error: socket creation, socket options, bind, or listen. A wildcard listener requests dual stack before binding, as Go does, and checks the current mode if a redundant option request fails. IPv4 fallback is only for unavailable IPv6 support, never an occupied port. The accepted bracketed IPv4 and empty hosts translate to their canonical address spelling; those two controls do not run a listener. A replay requires the frozen original Cargo archive and fails if it is missing.

Before launching its worker, each accepted TCP stream gets the connection options Go 1.26.3 attempts for a default listener: TCP no-delay, then keepalive enabled with a 15-second idle threshold, a 15-second interval, and nine probes. There is no application read deadline. These options are best effort: a no-delay error does not suppress keepalive; the first keepalive error stops that sequence without rejecting the stream. Pure tests check the order and injected errors, not live kernel failures or idle probe timing. This does not add custom listener options or Multipath TCP support.

The pure tests check error labels with injected outcomes rather than forcing resource failures. The Rust implementation starts an OS thread per accepted connection: if thread creation fails, it closes the unserved connection, logs the failure, and leaves the listener and existing workers active. This is not equivalent to the Go goroutine scheduler under resource pressure. Both versions read one delimiter-terminated record without a line-length cap; the 4 KiB buffer controls read-ahead, not record size. These tutorial semantics are not a production connection, memory, or overload policy. None of the pure tests starts a listener.


## Unchanged wildcard runtime qualification

    python3 -IB scripts/verify/verify-gbe-tcp-original.py --build-compiler \
      PINNED_GOBYEXAMPLE NEW_OUTPUT

This is also the hosted invocation. It builds the transpiler inside the
verifier from a fresh archive of the committed checkout tree and records
that commit, tree, build command, Go version and the exact executable
SHA-256. Worktree changes do not affect that build. To test an independently
built executable instead:

    python3 -IB scripts/verify/verify-gbe-tcp-original.py \
      EXACT_GO2RUST PINNED_GOBYEXAMPLE NEW_OUTPUT --expect-compiler-sha SHA256

That form binds the executable by digest but does not attribute it to a
source revision. Both forms separately record the verifier checkout commit
and tree. The verifier builds the original Go byte-for-byte, translates with the default compiler,
and runs the actual Rust debug and release executables without Go on PATH.
The source is pinned to Go by Example commit 0383d41e (Mark McGranaghan,
CC BY 3.0 Unported). The default 85-example build census is unchanged.

Each ordinary binary has its own fresh namespace, with `lo` the sole
interface, no bridges/port publishing and no earlier listener on 8090.
The hosted workflow uses its already installed Docker and an imported
empty local image with no registry pulls; local runs explicitly use
isolated user and network namespaces. If isolation fails, the proof fails
without launching any original program on the caller's network. No actual
outside endpoint or DNS is contacted.

The nine observations cover ASCII and Unicode trimming/uppercase, malformed
UTF-8/NUL, a line larger than the 4 KiB read buffer, close after the first of
two lines, empty text, EOF without a response, and a second connection
finishing while the first waits for its delimiter. The first resumes only
after that, proving the server did not serialize the two clients. Every
delimiter-terminated request must receive its reply and server EOF before
the harness closes the client write side. Only the incomplete EOF control
half-closes. A local synthetic EOF-dependent server confirms that the old
half-close could mask a missing delimiter-triggered reply. Exact reply
bytes, EOF/log message and clean SIGTERM are matched. Stderr must be empty
before the partial request half-closes, already contain its lone timestamped
EOF line when the client observes server EOF, and remain byte-identical
through the later responses and shutdown. An offline synthetic control
rejects the right text logged at the wrong stage. Only the real EOF log
timestamp differs; the complete raw streams and input/response receipts,
exact original Go source, attribution, and separate Go BSD license are
archived with hashes. This is not an IPv6/scoped-address, resource-pressure
or scheduler-performance claim.
