# Closed stdin ScanLines

Targets unchanged Go by Example **Line Filters** at
`0383d41ee84bd75e07cd5603944af1613477f421`. [Native qualification and artifacts](../../oracle/go-by-example-timers-and-stdin-lines/README.md).
One ordinary default Go 1.26.3 Linux/amd64-v1 command may construct a
typed stock `bufio.NewScanner(os.Stdin)` and consume it in one Scan loop.
Each current token is raw Go `Text` and may be held in an immutable string
local, printed, or passed to the already-qualified stock `strings.ToUpper`.
An optional terminal check of the actual scanner error may write it to
stock stderr and exit with a literal status. No custom split, size
override, other reader, escaping Scanner or string effects are admitted.

The generator emits a real bounded stdin reader, not a transcript or
from-start read to EOF. It matches the stock default ScanLines delimiter
and terminal CR/EOF behavior and 64 KiB token accounting, including
the exact over-limit error after any preceding complete lines. All input
bytes are kept raw until the source explicitly calls the Go Unicode
uppercase method. This scope requires dedicated readable blocking stdin
and writable stdout/stderr. Underlying OS descriptor error strings,
closed-pipe signals (#252), shared-reader read-ahead and arbitrary
reader/Scanner semantics are not claimed. Runtime effects are limited
to that stdin, stdout, stderr, and an explicit terminal source exit.

With pinned Go 1.26.3, Rust 1.93.1, existing before/after compilers and the
pinned upstream source tree, the native qualification recipe is:

    python3 -I scripts/verify/verify-gbe-stdin-lines.py OLD NEW GOBYEXAMPLE /fresh/receipt

It captures unmodified Go and Go-free Rust debug/release for two additional
typed fixtures and the original, comparing exit status and exact raw
stderr/stdout. The input tape includes malformed UTF-8, NUL, empty
records, 64 KiB delimiter/EOF boundaries, and deterministic arbitrary
bytes. An open synthetic input pipe proves a completed line is output
before EOF. Runtime reads no files or application/environment data.
The checker keeps full emitted Rust and per-input run receipts.
