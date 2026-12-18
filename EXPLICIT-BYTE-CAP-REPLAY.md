# Explicit byte-slice capacity checks without feature dependencies

Go can allocate extra capacity when converting a dynamic string to bytes.
The plain Rust lowering used an exact-length header. With none of the
feature-specific byte-capacity guards active, passing the conversion
through two ordinary helpers to `cap` used to return **32 in Go, 3 in
the generated Rust**. The compiler now refuses before writing a crate.
The diagnostic recommends explicit `make` and `copy` when capacity matters.

This check follows builtin `cap` of byte-slice headers back through
typed copies, views, append, field slots, nested byte-slice headers,
ordinary arguments or results (including a tuple passed as an argument),
range values, and local callable literals. A field slot can be shared across calls so
it does not keep a single call frame. The new
fallback runs only when no existing broader byte-capacity guard is
active. It retains those existing modeled-byte and contents-only
proof exemptions. It distinguishes the returned header from two
different calls to the same helper. Deep or branching graphs fall
back to a bounded conservative source walk. If the graph reaches an
opaque header source, the check refuses when the program contains an
actual unmodeled conversion it cannot prove is hidden. Index assignment, builtin copy and admitted append into nested
headers also take this path when backing storage may be shared. This is not
general alias analysis or a claim about unobserved capacity and aliasing. The Rust runtime and accepted code generation are
unchanged.

`./verify-explicit-byte-cap.sh [candidate] [baseline]` pins Go 1.26.3
Linux/amd64 and Rust 1.93.1. Fourteen native Go probes certify the capacities
seen through rebinding, call forwarding, tuple returns and arguments,
record fields and pointers, closures, nested slice headers, views,
indexed mutation, nested copy, range, and append. All fourteen fail before output in Rusty Gopher. A distinct call to the same header helper, explicitly sized
capacity, and a user function named `cap` remain byte-identical to
previous Rust and match Go in Go-free debug/release. Supplying the
baseline also runs its old Go/Rust mismatch.
