# Exported parametric eager and lazy selectors

This compiler feature matches an exported generic function by its typed Go
declaration and body, not by package path or symbol name. There must be a
single unconstrained T and three operands: a bool and two values of T or
zero-argument functions returning T. Each if/else branch must return the
appropriate operand or call it once. A selected Go call currently requires an
admitted scalar specialization. No lazy operand escapes. Direct compiled
zero-argument functions and a narrow set of inline thunks are supported;
arbitrary captures, function variables, generic function values and general
exported generic APIs remain out of scope.

Evidence: the full pinned hoshiumiarata/go-ifelse package at
4df63f16ba251cc672a75b521acf3b42a2fe13cb. Its two unchanged original tests
include testing.T.Error calls in unselected lazy branches. The compiler's
actual omit and unit-examples modes are exercised. The generated Rust must
run offline with no Go executable in PATH, debug and release, and output files
must replay byte-identically. A second module records exact eager operand
order, short-circuit behavior, chosen panic and an eager unused argument panic.
A mutation eagerly calling both thunks must trip the original negative
assertions even when both results still match. These are external package
results; neither fixed benchmark cohort changes on account of this witness.

## Replay

With Go 1.26.3 and Rust 1.93.1 on Linux amd64 and an independent, current
compiler executable, run from the repository root:

    bash branch-proof/replay.sh /absolute/path/to/go2rust

For all test outcomes and raw logs, retain the newly created working directory
printed by the script. The supplementary executable test uses Rust without
network and only a short allowlist of native toolchain programs. Input
licenses and upstream source hashes are retained alongside the source.
