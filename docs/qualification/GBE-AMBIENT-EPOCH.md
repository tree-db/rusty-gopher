# Bounded ambient Epoch for GNU/Linux

The unchanged [Go by Example Epoch lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/epoch/epoch.go)
now has a narrow default path on 64-bit Linux x86_64 glibc. It produces a real
clock sample, preserves epoch projections and prints the host-local
calendar, numerical offset and zone abbreviation for the checked
settings. Other stock Time operations and layouts still require their
separate opt-in profile. Output is never silently converted to UTC.

The existing checked closed Epoch grammar, numeric bounds, timestamp
arithmetic and monotonic window are unchanged. The ambient path is
separate from `--utc-clock`, which emits exactly the original Rust and
profile receipt. With no arbitrary handlers, callbacks or replacement
imports admitted, glibc's `localtime_r` supplies the offset and zone from
the trusted system asset. This is an OS adapter, not a new timezone
parser or time database. Initialization binds libc to the canonical
absolute file that was actually checked, not its own guess at a
relative zone name or the host's default directory. The closed
generated main can neither observe that process-local binding nor
export it to another process.

The checked named zone assets are `Etc/UTC`, `America/New_York`,
`America/Los_Angeles`, `Pacific/Honolulu`, `Asia/Kathmandu`,
`Europe/Amsterdam` and `Australia/Lord_Howe`. Unset TZ or
`/etc/localtime` is supported when the system file resolves to one of
those assets, as are absolute settings resolving to a checked asset
under the system zoneinfo tree. Go's explicit/empty UTC cases bypass libc, including
when the runtime interprets an empty TZ differently. Non-UTC output
is bounded to Unix seconds in 1969–2037. Programs in the new default
path fail explicitly with exit 2 for other timezone identities,
leap-bearing zone files or an incompatible runtime zone path; they
never choose a fixed offset instead. An arbitrary `TZDIR` override is
not accepted for libc lookup. The ordinary stock Go SHA pins in the
emitted profile receipt include local timezone loading and formatting
parity sources. The declared profile assumes an unmodified Linux
system timezone database and standard glibc system zoneinfo directory.

    python3 -I scripts/verify/verify-gbe-ambient-epoch.py COMPILER PINNED_GOBYEXAMPLE NEW_OUTPUT

The verifier derives a separate native Go display oracle for the
absolute sample in each unchanged Go/Rust command's actual wall-clock
bracket, not a cross-process timestamp equality. It also compares
exact cross-language bytes at negative/zero Epoch, DST gaps and folds,
and a fractional-offset transition. Debug/release require Go-free
PATH and include explicit unsupported-zone and out-of-window controls.
A test-only native witness checks the exact absolute binding and a
separate negative supplies an alternate zone tree with wrong content.
The existing explicit UTC/Epoch, Time and Time Layout verifiers remain
independent regression checks. See
[`evidence/gobyexample-epoch-ambient/result.json`](../../evidence/gobyexample-epoch-ambient/result.json)
for the paired evidence.
