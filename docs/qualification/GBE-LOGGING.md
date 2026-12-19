# Native classic and structured logging

The unchanged [Go by Example Logging lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/logging/logging.go)
uses default admission on the Linux x86-64 GNU LP64 (glibc) host profile. It needs both
classic logging and structured JSON. The proof is one straight-line
ordinary command, with stock typed log objects and operations and no
logger, handler, method-value or buffer escape.

* Classic package/local loggers write authentic output to stderr, stdout,
  or a private buffer. Prefix and flag changes apply in source order.
  Date, time, microseconds, explicit UTC, placement of the message prefix,
  and short source lines are supported without exposing absolute paths.
  Only single-physical-line calls and sources without position directives
  qualify for caller coordinates. Raw message bytes stay raw.
* A sealed stock JSON handler with nil options supports Info on stdout
  or stderr. Plain constant string, boolean and integer key/value
  records retain field order and duplicate keys. Native byte processing
  follows the pinned Go escaping rules including malformed UTF-8 and
  line separators; it is not a generic JSON API.
* Each event independently samples the real system clock. The native
  Linux x86-64 GNU LP64 calendar adapter uses the host's standard time-zone data.
  The time-zone profile expects Go and libc to agree on civil time
  for the selected zone; known reproducible UTC, UTC-10 and UTC+05:45
  are verified. It does not promise parity across inconsistent zone
  databases, unusual host clock ranges, leap-second time-zone profiles,
  or unusual POSIX TZ configuration strings. The emitted runtime is
  target-gated before its FFI is compiled; x32, musl and other targets
  get an explicit compile-time refusal, not a fallback calendar ABI.
* Terminal stock Fatal/Fatalln is a real exit after logging. A terminal
  stock Panic with printable ASCII arguments logs first, then emits the
  panic line and exits 2. Machine-specific stack frames and unwinding,
  recover, defers, ignored stdout/pipe errors outside writable streams,
  arbitrary handlers/options, file sinks and dynamic values are not part
  of the proof.

    python3 -I scripts/verify/verify-gbe-logging.py EXISTING_COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE

The original verifier checks every stdout/stderr row, including the
actual Caller's line number, in independent live brackets with TZ pinned
per run. A focused fixture checks raw bytes, exact JSON lexical escapes
and duplicate keys, a UTC microsecond line, and buffer snapshots.
Separate terminal fixtures check exit and ordered output; five valid-Go
negatives verify atomic translation refusal. Generated debug and release
execute with neither Go nor the original sources available. The verifier
checks the native glibc C layout against fixed sizes and offsets and
checks x32 and musl target cfgs without claiming cross-compiled execution.
