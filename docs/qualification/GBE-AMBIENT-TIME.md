# Time: local display and explicit UTC in one command

The unchanged [Go by Example Time lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/time/time.go)
can run on the default, bounded 64-bit GNU/Linux profile. Its actual
`time.Now()` stamp prints in the supported ambient local zone. Its
explicit `time.Date(..., time.UTC)` and wall-only Add results stay UTC,
even when the real local offset is nonzero. Variable bindings retain
each stamp's identity; absolute comparison and duration arithmetic do
not reinterpret the underlying instant.

This is not support for arbitrary Go time programs. The existing
[Epoch system-zone and ABI guard](GBE-AMBIENT-EPOCH.md) supplies local
display and rejects an unproved runtime zone before output. The native
`Time` adapter runs that guard only if an actual local display can be
observed; a proved UTC-only program need not consult the local zone.
The existing UTC getters are enabled only for proved UTC stamps in this
mixed profile. No new local calendar or Location getters, general
`time.Date` normalization, monotonic Add, or Time Formatting/Parsing
claims. The compiler emits exactly the old artifacts for explicit
`--utc-clock` Time and for pure default Epoch.

## Replay

    python3 -I scripts/verify/verify-gbe-ambient-time.py COMPILER PINNED_GOBYEXAMPLE NEW_OUTPUT

Go 1.26.3 and Rust 1.93.1, same pins as the Epoch verifier.
The verifier uses six actual timezone settings and brackets the live
clock in each original Go and generated native Rust debug/release run.
A separate stock Go display oracle checks the Local stamp at each
run's exact sampled instant. It then reuses the independent UTC
arithmetic checker on the remaining 20 unmodified output rows,
including signed durations, exact float conversions and Add. It does
not compare different live clock samples byte for byte.

The [receipt](../../evidence/gobyexample-time-ambient/result.json) contains
66 deterministic mixed Local/UTC rows per Rust profile at DST
boundaries and the unchanged signed-extrema/UTC probe. The latter
works even with an unavailable ambient zone because it observes no
local display. An emitted-runtime mutant that loses the UTC bit on
Add fails the stock-Go comparison. Valid stock Go programs for local
getters and the unchanged Time Formatting/Parsing lesson still refuse
this native profile atomically. The prior explicit UTC Time/Layout
and default ambient Epoch verifiers also pass.
