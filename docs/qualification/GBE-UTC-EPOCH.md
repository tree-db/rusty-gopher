# Real Epoch clock under an explicit UTC profile

The unchanged [Go by Example Epoch lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/epoch/epoch.go)
can target an explicit `--utc-clock` source profile. It does not count
toward default coverage. The reference runs with `TZ=UTC` and writable
stdout. The generated command always uses UTC, reads no time-zone setting
or file, runs no helper process and does not consult Go at runtime.

The checked isolated ordinary main can bind a single time or integer
value per declaration and print one proved value with stock fmt.Println.
Supported typed stock operations are real time.Now, Unix/UnixMilli/UnixMicro,
and the Unix, UnixMilli, UnixMicro and UnixNano projections. Calendar
construction is checked for years 0001 through 9999; the standard Go
UnixNano contract applies only when the result fits signed 64 bits.
One SystemTime sample produces all projections of a stamp. A real native
monotonic suffix measures time since the native command began, not Go
runtime start; the two processes' clock values are not byte-compared.
No general time zones, Date or layout formatting/parsing are asserted.

    python3 -I scripts/verify/verify-gbe-utc-epoch.py EXISTING_COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE

Each original Go and native debug/release run gets its own wall-clock
bracket, exact raw UTC formatting and epoch-inverse checks from the same
sample, plus a bounded independent monotonic measurement. A second command
has deterministic negative nanosecond, millisecond and microsecond edges,
the Gregorian lower date boundary, and a leap day. Both native profiles
are built Go-free after removing the input Go files. Missing opt-in,
non-UTC zone selection and out-of-scope calendar construction refuse
atomically. Native replay is required before qualification.
