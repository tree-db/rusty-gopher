# Go by Example: Variadic Functions

Candidate scope: direct stock `fmt.Print([]int, string)` expression
statements in ordinary production functions only. The exact typed stock
function, builtin parameter representations, no ellipsis and ignored
`(n, error)` are required. An interface box, defined slice/string,
other argument pattern, result use, or nested/retained callable is not
admitted. Ordinary `...int` construction and expansion remain the
existing compiler behavior.

The two operands are evaluated exactly once before rendering. The slice
header keeps its backing, so writes to an element by a checked sibling
call are visible in the formatted output. Existing stable-local checks
protect header rebinds, traps and borrow lifetimes. Output uses an existing
integer-slice renderer, followed by the exact string bytes: no inserted
separator (one operand is a string) and no newline. The specialized writer
flushes before returning; it doesn't claim ignored I/O error, broken-pipe
or concurrent stdout behavior. Prior slice `Println` is unchanged.

`verify-variadic-functions.py` pins Go by Example source bytes from commit
`0383d41ee84bd75e07cd5603944af1613477f421`; the earlier baseline refused
at line 13. The planned replay includes the entire original, selected
nil/empty/spread/body-alias controls, and exact raw bytes before a bounds
trap. The live child runs without exiting or reaching a newline, so the
missing-flush mutant is not rescued by process-exit flush. This file
records an intended test, not a proof that the lesson currently passes.
