# Opt-in native HTTP/1 replay

The [locked profile](../../.github/workflows/http1-static-profile.yml) compiles the original Go by Example static HTTP handlers to native Rust. It is not the default translator path or general net/http support. The verifier also runs the unchanged ordinary Go and emitted Rust debug/release executables on their original `:8090`. Each runs in its own fresh Linux network namespace with loopback as the only interface; inability to isolate is a hard failure, not a fallback bind. Four valid request comparisons and three responses across concurrent and reused connections cover both routes, HEAD, and missing paths. The raw original receipts are separate from wrapped fixture tests. Three additional persistent HTTP/1.1 requests exercise the original server's missing and malformed Host (400) and unsupported body-free Expect (417) behavior. The client sends no Connection header and does not half-close; the verifier requires an advertised close, real bounded EOF, and a successful separate request after each rejection. The exact wire bytes are archived separately since parser error framing and reason phrase can differ. For captured close/EOF streams the parser must consume exactly the captured bytes, including any declared framing, not just return the expected body. Synthetic fixed-length, HEAD and zero-length 417 negatives reject trailing bytes. The emitted wildcard host/8090/route call is checked directly, and a distinct 127.0.0.1:18081 emission is checked and compiled without opening a listener.

On hosted Ubuntu the job uses the preinstalled Docker service in `--network none` mode, with a locally imported empty filesystem image (`--pull never`). The workload has no added capabilities and cannot read the Docker socket, credentials, or Go/Rust toolchains; only the system Python/runtime, exact binary and probe files are mounted read-only, with one writable receipt directory. The same in-container guard verifies the separate network namespace and sole loopback interface before launching the exact compiled program. Local invocation still supports explicit isolated user/network namespaces.

For the prior wrapped-fixture checkpoint, see the [37-case generated crate and provenance](recorded/50573672308/), including raw HEAD suffix, body-free Expect and Host, OPTIONS *, and transfer framing. Three more responses exercise the real production loop over concurrent and reused loopback connections. The [32-case archive](recorded/50572156069/) and [eight-case archive](recorded/50570580864/) are earlier checkpoints.

Scope is the bounded body-free profile, not general parser equivalence. For malformed Host on a HEAD request, the adapter rejects and closes without emitting a body; it deliberately does not reproduce Go's raw pre-handler parser diagnostic bytes. Valid handler HEAD responses are separately verified to emit no payload. No claim for arbitrary parser reason phrases/framing, bodyful Expect, HTTP/2, CONNECT, or upgrade.

## Independent Context extension

With the Context extension present, the same hosted verifier also builds
the unchanged Go by Example Context command and its exact emitted Rust
counterpart in both native Rust profiles. It does not append a test shim
to any Context binary. Once isolated, the ordinary wildcard listener is
reachable only inside its own verified private loopback namespace. A
caller-namespace negative control refuses before launching the command.

A successful extended run writes a distinct `context.json` receipt,
`generated-context/` output and `context-original-wildcard/{go,debug,release}/`
raw transcripts. The receipt requires unchanged original and generated
sources and matching full-close cancellation, write-half-close 500
cancellation, and concurrent uncanceled timer 200 in all three profiles.
The emitted wildcard host, port 8090, route-table call, and sole `/hello`
Context registration are checked before compilation. Separate host, port,
and route-table mutants must fail that check. A separate regression fills
the original command's stdout pipe and first observes that its own child is
blocked in a Linux pipe write to fd 1, without tracing or additional
capabilities. Only then does it require an independent no-log 404 while
stdout is still full. It drains only the marker, then checks the blocked
handler's start, cancellation, deferred end, and 500 response. On the
unchanged concurrent timer request, the verifier fills stdout after START
and the two peer handlers finish, observes its deferred END blocked in a
real fd 1 write, and requires the response socket to remain quiet until
stdout is drained. This uses the same ten-second request, not a new timer
case. Another control completes six sequential ten-second requests on the same open
connection (more than 60 seconds) using the unchanged command. For packages
with Context handlers the transport keeps the header timeout and separate
stalled socket read/write limits, not an elapsed connection lifetime cap.
The original three cases, pressure receipt, and keep-alive transcript
remain distinct.
Context success replies are limited to 2048 formatted bytes. Go buffers
those until the handler returns; larger writes can reach the wire before
the deferred log and are not translated by this profile.
It does not establish general Context, select, HTTP request-body, or
pipelined cancellation support. The independent static receipt and its
existing rows are retained even if the Context proof fails. This opt-in
proof is not part of default Go by Example coverage.
