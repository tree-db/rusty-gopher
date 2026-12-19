# Scoped binary32 storage and conversions

Run `./scripts/verify/verify-binary32.sh` with Go 1.26.3 Linux/amd64 v1 and Rust 1.93.1.
The translator lowers float32 values in local fields and slices, comparisons,
and explicit float32/float64 conversions. Finite Go constants are rounded
directly to binary32, not via a binary64 intermediate. Runtime NaN payload
bits, float32 arithmetic and formatting, and dynamic conversions between
integers and float32 are outside this change.

Go and Go-free Rust debug/release compare 4,132 rows covering runtime rounding,
signed zero, normal and subnormal boundaries, overflow, NaN classification,
sliced overlapping copies, and the double-rounding trap. Unsupported Go-valid
programs must reject atomically.

In composition with the fixed hex and FNV-1a adapters, these representations
move unchanged TreeDB BRQ and RaBitQ beyond their first float32 fields. BRQ
then reaches wrapped error formatting, while RaBitQ reaches slice reads
mixed with sibling calls. Neither package is claimed fully translated.
