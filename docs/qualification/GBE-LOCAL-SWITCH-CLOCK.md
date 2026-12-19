# Native local clock seam for Go by Example Switch

This is not qualification of the complete Switch lesson. It implements
part of the unchanged [Go by Example Switch](https://gobyexample.com/switch)
sample (Mark McGranaghan et al., upstream CC BY 3.0), pinned to
`0383d41ee84bd75e07cd5603944af1613477f421`, Git blob
`42f8eed284f7cb35d70e617428b855914eb4828a`, SHA-256
`b2699eb16c0b0bc8a5b7388077e374252c932e8fcf4708352d1a257058815d41`.
Scalar multi-argument Print and general typed switch are separate.

The proof imports stock `time` only for ordinary direct `Now`, exact value
methods `Weekday` and `Hour`, and the checked seven stock weekday constants
in tagged switch cases. An immutable local stamp may be used only as the
receiver of these proved calls; there is no time object exposure, methods
as values, clock mutation, boxing, or general date API. Hour is restricted
to a direct literal comparison in a tagless switch case or a sole direct
stock Println argument; numeric Weekday Println requires explicit `int`.
A tagged weekday compares only exact stock constants. Every Now samples
actual native SystemTime once in its original position; the local clock
and the existing opt-in UTC scope remain distinct.

## Runtime qualification

No libc time zone interpretation and no zone path from arbitrary environment
text. The pinned Linux x86-64 context covers:

- `TZ=` and `TZ=UTC` as UTC.
- Exact names `Etc/UTC`, `Pacific/Honolulu`, `Asia/Kathmandu`,
  `America/New_York` and `Europe/Berlin` from the first stock Go Linux
  directory, `/usr/share/zoneinfo`. A canonical link must land on one of
  these exact files and the runtime must open the same bounded regular
  TZif file without following another symlink. The normal actual system
  files must be present for qualification.
- Unset TZ uses the explicit `/etc/localtime` file, a regular file there or
  a canonical link into the approved files. If it does not exist, the
  stock pinned zone archive has no `localtime` entry, so UTC is supported
  only without an alternate `GOROOT`. A dangling or unapproved link refuses.
- Go uses the actual validated TZif data for these choices. The runtime
  implements bounded version 1/2/3 explicit transitions (no leap records),
  one-type fixed files, and checked simple fixed footers. An instant
  before the first explicit transition, or at/after the last transition
  with a dynamic or mismatching footer, refuses. This deliberately does
  not implement POSIX tail DST rules; DST-heavy standard districts work
  while their explicit tables cover the actual sampled instant.
- Unsupported runtime settings, including TZDIR/ZONEINFO overrides, POSIX
  TZ specifications, absolute paths and other zone names, report a clear
  exit 2 before making a calendar choice. The Go runtime behavior outside
  this bounded supported profile is not being emulated. In particular do
  not confuse that refusal with accepting Go's invalid-TZ UTC fallback.

## Replay

```sh
python3 scripts/verify/verify-gbe-local-switch-clock.py /path/to/go2rust /path/to/pinned/gobyexample /new/evidence
```

The independent stock Go helper brackets each genuine original-position
timestamp in the seam fixture under unset, empty, UTC and five named zones.
Native Rust debug/release must take the locally valid weekday/hour
branches; a timestamp at real midnight, noon or DST shift may legally fall
on either side of the bounded Go bracket. Signed-midnight and non-hour
offset unit fixtures, explicit transition EOF and fixed footer behavior
and stock absence handling are deterministic checks against the exact emitted
Rust implementation (the verifier does not alter host /etc/localtime).
Also checks six unsupported runtime settings and eight Go-valid atomic
source refusals. All generated Rust for this seam is archived; this is not
the complete upstream Switch crate.
