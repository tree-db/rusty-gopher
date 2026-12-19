# Unchanged Timers and Line Filters

Exact original Go by Example lessons at pin 0383d41ee84bd75e07cd5603944af1613477f421,
using the pinned Go 1.26.3 Linux/amd64 and rustc 1.93.1 toolchains.
The original source pins, exact compiler binary and compiler source tree,
verifiers, and scoped fixture preflight are in provenance.json.

The unchanged [Timers](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/timers/timers.go)
and [Line Filters](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/line-filters/line-filters.go)
sources and their mechanical Rust adaptations are attributed to Mark
McGranaghan, [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/),
as noted in the [pinned upstream README](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/README.md#license).
The scanner-derived Go runtime material carries the existing Go license
and patent notice.

- **Timers:** Three stock Go runs plus Go-free Rust debug and release
  observed Timer 1 fired, then Timer 2 stopped, with state/exit/stderr
  recorded and each run taking at least 3.95 seconds. The verifier permits
  either documented outcome if the second timer races the stop, not an
  unrestricted output or a scheduling fairness claim. Three emitted-runtime
  unit tests (the test runner log omits one trailing blank line), four
  explicit native legacy runtime refusals (two modes per
  Rust profile), and three Go-build-only atomic source refusal controls
  passed. Unchanged original and emitted crate are complete.
- **Line Filters:** Each Go-free Rust profile matched stock Go stdout,
  stderr and exit status on 63 pipe inputs: 40 unchanged-lesson inputs,
  12 typed-alias controls, and 11 scanner-only controls. Inputs include
  raw byte strings, Unicode uppercase behavior, real output before
  sender EOF, and the 64 KiB scanner boundary. Exact predecessor-compiler and explicit-heap refusal modes are separated from six unsupported source forms.
  The receipt contains deterministic stdin/stdout SHA-256 and exact stderr
  hex rather than copies of the large deterministic case data. Each
  generated crate is complete.
- **Neighbor smoke, emission only:** The full emitted Select, WaitGroups,
  Channel Synchronization, and Generics stock/default and pinned heap
  crates were byte-identical to the previously native-qualified artifacts.
  This is not a fresh native execution of those neighboring lessons.

Replay the two qualified verifiers with the unchanged Go by Example
snapshot and exact compiler hashes from provenance.json. Choose fresh
output directories. After building the indicated compiler sources:

    python3 -I verify-modern-timers.py UPSTREAM NEW NEW_SHA TIMER_OUT
    python3 -I verify-gbe-stdin-lines.py OLD NEW UPSTREAM SCANNER_OUT

These are two bounded stock-profile lessons, not general conversion of
goroutines, arbitrary timers, or the entire bufio Scanner API.
