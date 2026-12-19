# Bounded standard fmt command formatting

This path adds typed native Rust rendering for a narrowly statically parsed
format on ordinary direct `fmt.Printf` statements and direct
`fmt.Fprintf(os.Stderr, ...)` statements returning no observed count/error.
The latter requires every use of the authenticated `os` import to be this
exact process stream. Writers, first-class formatters, any custom formatting
dispatch, arbitrary format strings/argument indexing, and dynamic width are
outside the boundary. Existing supported printf sites retain the old path.

The byte-for-byte claim is for writable stdout and stderr. This lowering,
like the existing native stdout path, discards write/flush errors. A pipe
whose reader has closed can yield EPIPE on fd 1 or 2: stock Go normally
terminates via SIGPIPE (unless ignored), while the emitted Rust command
can continue. Process signal parity for closed pipes is not claimed.

- Record %v, %+v, %#v and %T use ordinary named, package-level, method-free
  nonsynthetic scalar field values in their Go order. Built-in aliases byte/rune print canonical uint8/int32;
  unsupported defined non-record types fail closed. No Rust Debug output.
- %p on the named record requires a native pointer to an ordinary Go slot.
  The actual per-process address is formatted; no numeric cross-process
  identity guarantee. A nil record pointer renders 0x0. Static table-row
  addresses are not admitted by this path.
- Signed integer %b and %x distinguish sign from magnitude even at int64 min.
  String %x expands raw bytes. Space widths on d/f/s are at most 128; string
  width counts Go UTF-8 decoding units, including one malformed byte at a time.
  Native binary64 f/e/E with precision 0..32 uses Go sign/exponent spelling.
  The float-profile receipt names only the actual new verbs emitted.
- All source operands are staged once before formatting and the real
  stdout/stderr write. Existing observable-order and capacity fences remain.

Run `python3 scripts/verify/verify-gbe-fixed-format.py OLD NEW PINNED_UPSTREAM [EVIDENCE]` with
Go 1.26.3 and Rust 1.93.1. The pinned lesson is checked without source changes.
Separate scoped source checks aliases, distinct-live and typed nil addresses,
raw output/width/escapes, live fields, signed extremes, precision and nonfinite
values and the real stderr stream, including escaped and raw Go import paths;
eight valid Go programs are atomic negative
controls. The emitted program is rebuilt without Go or its source directory
for both profiles. Only normalized pointer identities (not addresses) are
retained in optional receipts; every other stdout byte and all stderr bytes
must match independently in both profiles.
