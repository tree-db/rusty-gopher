# Full unchanged Go by Example Switch replay

Presents a standalone proof for the whole unchanged upstream [Switch
lesson](https://gobyexample.com/switch) (Mark McGranaghan et al., CC BY
3.0), pinned at `0383d41ee84bd75e07cd5603944af1613477f421`, Git blob
`42f8eed284f7cb35d70e617428b855914eb4828a`, SHA-256
`b2699eb16c0b0bc8a5b7388077e374252c932e8fcf4708352d1a257058815d41`.

    python3 -I scripts/verify/verify-gbe-switch.py COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE

Use the stock Go 1.26.3 Linux amd64-v1 and Rust 1.93.1 Linux x86-64 GNU
qualification profile. The original file is compiled as-is once in stock
Go and translated once using the default compiler profile, with no
clock/test fixture edits. Native Rust replay uses locked offline Cargo
with Go-free PATH after the original Go module and reference executable
have been removed. No synthetic clock or time-zone filesystem changes.

Run the real command with `TZ` omitted if the system's actual
`/etc/localtime` is in profile, explicit empty and UTC, and the five
approved system TZif names listed in the clock profile. Omitting `TZ`
does not mean injecting UTC or the tool's parent TZ. Explicit named
fixtures must be the exact approved bounded regular system files, and
every run independently verifies those bytes remain stable. Any absent
case outside the available profile is recorded as not qualified; named
case, compile, timeout or semantic failures fail the qualification.

An independent Python standard `ZoneInfo` oracle reads the matching
bounded TZif files. For each process separately, bracket the whole
execution with UTC wall readings and an independent monotonic bound.
Enumerate the civil state for every intersecting UTC second, including
any real midnight, noon, weekend, or offset transition in that short
interval. The two original `time.Now` calls are source-ordered; check
the printed pair against every possible chronological combination from
that process's bracket. A different process may validly report a
different side of a boundary. The initial scalar switch and final raw
type-switch lines must match the fixed exact bytes. Nonzero exit or
nonempty stderr is a failure. Unit self-checks exercise a UTC
Friday-to-Saturday midnight and noon on known boundaries; the actual
qualification always runs at actual host time.

Evidence includes unchanged pinned Go file, complete generated Rust
crate, captured stdout/stderr, compiler digest and toolchain versions,
and each run's time bounds, independently inspected civil states,
permitted outcomes and exact verdict. No native executables are kept.
This is not an arbitrary timezone, local time, formatting or interface
ABI claim.
