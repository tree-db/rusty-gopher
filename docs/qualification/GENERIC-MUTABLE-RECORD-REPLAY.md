# Finite generic mutable record ABI

The first profile covers exported Go structs with one unconstrained type
parameter and exactly one private slice field of that parameter type. It
accepts direct qualified constructors and ordinary pointer-receiver methods
with the bounded typed body grammar. No general generic method system or
capacity introspection is added. It emits both builtin int and string ABI
specializations independently of whether the selected package uses them
internally. Other calls, function values and method values stay fail-closed.
The generic records and specialization ledgers name every concrete public
output by its type and original declaration, not by inferred Rust layout.

This admission requires the existing opt-in Go heap append profile
go1.26.3-linux-amd64-v1-heap. It does not change default compilation or claim
general Go allocator equivalence. The existing Go pointer and slice runtime
preserves distinct pointer slots, shared slice backing and shallow copies.

Replay with pinned Go 1.26.3 linux/amd64 and Rust 1.93.1:

    bash scripts/verify/verify-generic-mutable-records.sh /absolute/path/to/go2rust

The witness is the full unchanged stack subpackage from zyedidia/generic
fa8e3265198be8ef21f42badd2a087cb042f82f9. The production counterpart and ABI
ledgers are checked, with a byte-identical second emission. A separate Go
client fixture uses both concrete constructors, direct methods, addressed
zero values and a shallow copied Go record. Its exact translated test passes
in offline Go-free Rust debug/release. The original upstream TestSimple and
Example are run in Go, not claimed native; their captured test callbacks
remain a separate compiler step.

A separate Go-free Rust executable uses the public ABI as an outside crate.
Two independent seeds and two concrete types give 16,384 mixed operations
and 16,656 observation lines per profile. Compare every emitted line against
the Go reference under the heap profile; inspect empty versus stored zero,
pointer alias versus explicit copy, and shallow header sharing before
growth then backing detachment after growth. Each Rust profile exercises
eight nil-receiver methods on each of two concrete types. Exact Go-valid
int64, constructor-as-value and method-as-value controls must refuse at the
named source before creating a crate or even a symlink.

This is a new production package outside the fixed comparison cohort.
