# Time Formatting/Parsing under the existing UTC clock profile

The unchanged [Go by Example Time Formatting/Parsing lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/time-formatting-parsing/time-formatting-parsing.go)
uses the same opt-in `--utc-clock` profile as Epoch and Time. This does
not add a default pass or claim Go's general time layout language.

The same real single clock sample feeds the four admitted UTC layouts.
The native methods cover RFC3339, the two illustrated custom clock and
calendar layouts, and the UTC fractional layout that truncates to
microseconds and strips trailing zero digits. Exact typed numeric
`fmt.Printf` for the shown six-field format evaluates the operands
before its write. It uses Month's numeric value because Go's `%d`
does not invoke Month.String.

Only the exact stock two-result `time.Parse` with checked constant or
immutable literal-alias arguments can be folded, on a bounded family
of layouts. The translator calls its pinned stock pure parser with
UTC explicitly, never user code or the compiler process's local zone.
Only the UTC result is admitted. The parse stamp constructor separately
allows year 0000 (Go uses it when a layout omits the year); the existing
general constructor and Add bounds remain 0001–9999. The error result's
only observable use is direct typed Println (including its already
supported immutable alias); exact stock ParseError text is printed raw.
Dynamic layouts and inputs, named or nonzero timezone results,
arbitrary Printf, and open err operations stay outside the proof.
The generated program needs no Go, zone database, or external process.
As with the earlier clock adapters, stdout must be writable.

    python3 -I scripts/verify/verify-gbe-utc-time-layouts.py EXISTING_COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE

Each Go/Rust original run is validated inside its own real-clock bracket,
checking all eight rows and their shared stamp, not equating clock
samples from separate processes. A separate deterministic exact-byte
case checks midnight, noon, month/day padding, year-zero leap day, no
fraction after sub-microsecond truncation, raw bytes, and good/bad
parse statuses. Eight compile-valid atomic refusal controls include
the unchanged original without the explicit profile. Generated debug
and release run without the Go source or Go on PATH.
