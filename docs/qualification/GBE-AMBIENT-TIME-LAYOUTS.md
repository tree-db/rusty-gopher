# Time Formatting/Parsing with live Local formats and bounded Parse

The unchanged [Go by Example Time Formatting/Parsing lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/time-formatting-parsing/time-formatting-parsing.go)
runs in the scoped default 64-bit GNU/Linux ambient profile. One real
`time.Now()` sample supplies RFC3339, 12-hour clock, padded weekday/date,
and microsecond-trimmed ISO formats using the actual local wall components
and offset. The original exact six-field `Printf` uses those same local
calendar components and keeps its literal `-00:00` suffix unchanged. It is
the only new ambient numeric-getter admission, not a general Local
`Time` API or Go layout language.

The original Parse inputs are constants. The pinned Go parser still
provides the instant, fractional seconds, year-zero UTC and exact
ParseError text. A valid, in-window RFC3339 `+00:00` or `-00:00` then
performs the one runtime lookup needed to match Go:

- If Local's offset at the **parsed instant** is zero, retain that Local
  stamp, including the abbreviation and any subsequent transition.
- Otherwise retain unnamed fixed zero, displayed as `+0000 +0000`.
- Explicit `Z` and unzoned Parse are UTC, not a match against Local.
  Wall-only Add carries a stamp's selected identity forward.

Other numeric-offset parse grammars, nonzero numeric offsets, dynamic
arguments, and arbitrary Local getters/layouts remain unsupported.
The [Epoch](GBE-AMBIENT-EPOCH.md) checks still fence the runtime timezone,
and this mixed path also checks the trusted `Europe/London` system file.
A wholly UTC-only program requires no proved ambient zone. This change
introduces neither a timezone parser nor another timezone database.

## Reproduce

    python3 -I scripts/verify/verify-gbe-ambient-time-layouts.py COMPILER PINNED_GOBYEXAMPLE NEW_OUTPUT

The [receipt](../../evidence/gobyexample-time-layouts-ambient/result.json)
checks all eight original rows in seven real timezone environments,
in native Go and Go-free Rust debug/release. Each process's live sample
is independently bracketed and compared to the original Go formatter
at that same microsecond. There are 70 exact deterministic rows per
Rust profile: London GMT through BST after Add, explicitly UTC, unnamed
zero, signed-zero equivalence, and year zero. The UTC-collapse runtime
mutant fails the Go comparison. Six valid-but-unadmitted Go cases
refuse without a crate; unknown runtime Local fails explicitly.

The independent explicit UTC layout, default Time and default Epoch
generated crates are byte-identical against the #324 Time compiler.
The older focused verifiers also pass. The
[full generated original crate](../../evidence/gobyexample-time-layouts-ambient/generated/)
has a [source hash manifest](../../evidence/gobyexample-time-layouts-ambient/GENERATED.sha256);
no build outputs or dependencies are archived.
