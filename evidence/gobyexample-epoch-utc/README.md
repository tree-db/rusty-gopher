# Unmodified Epoch lesson, explicit UTC profile

Go by Example is unchanged at the pinned SHA printed in the receipt. The emitted program samples the real host wall clock and native monotonic elapsed time, not a replayed timestamp. It converts and formats that sample in UTC; the Go oracle is launched with literal `TZ=UTC`. Each process is checked against its own measured clock interval, with consistency between seconds, milliseconds, nanoseconds, fractional text and inverse constructors. Independent fixed negative Unix inputs and a leap day match byte for byte. Unsupported timezone and range cases fail without a generated crate.

Run `python3 verify-gbe-utc-epoch.py COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE` with stock Go 1.26.3 and Rust 1.93.1. The work does not count as default coverage or add Time/Time Formatting support. Full generated crates are emitted by the verifier and archived here.
