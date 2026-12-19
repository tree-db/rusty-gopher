# Time on the existing closed UTC clock profile

The unchanged [Go by Example Time lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/time/time.go)
uses the same explicit `--utc-clock` mechanism and bounds as Epoch.
This source packet does not claim default coverage or general Time values.

A local, immutable exact stock fmt.Println alias can be called directly.
Date takes genuine stock UTC and constant normal Gregorian components.
The pinned Go compiler computes that constant date; the generated
program's current-time sample is still real. The Stamp supplies natural
calendar components, stock English names, comparison, and signed
nanosecond differences. Comparison and Sub use monotonic values only
when both stamps carry them, and Sub saturates at signed 64-bit limits.
Unary Duration minus wraps at the signed minimum. The narrower Add
admission applies to proved wall-only stamps when the complete
destination range stays within years 0001 through 9999.

Duration output reuses the existing stock duration formatter. Hours,
Minutes and Seconds perform integer quotient/remainder first, then
the separately rounded binary64 division and addition; their output uses
the pinned Go shortest binary64 formatter. This does not add named-zone
logic, monotonic Add, variable Date normalization or Time layouts/parsing.
The reference uses UTC and writable stdout.

    python3 -I scripts/verify/verify-gbe-utc-time.py EXISTING_COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE

The verifier checks all 21 original output rows per live clock bracket
and exact same-process time/duration relationships, rather than comparing
different clock samples. A separate deterministic command checks both
saturation limits, wrapping min negation, signed float/text formatting,
late leap-day rollover and name/getter behavior. A test-only extension
of the exact generated Stamp runtime forces its wall and monotonic
orders to disagree, and checks Before, After, Equal and Sub in both
directions and with either side lacking monotonic time. The production
runtime is restored before saving the emitted crate. Both Rust profiles
run after removing the Go source with no Go on PATH. Six atomic controls
guard default admission, alias mutation, zone, invalid normal calendar
components and unsupported Add forms. The invalid-date fixture first
verifies that unchanged pinned Go normalizes February 30 to March 1.
