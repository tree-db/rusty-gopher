# Total nominal integer Stringer: direct stdout only

This source packet follows the exact private static map lookup proof. It
adds a narrowly stated compiler feature, not a Rust rewrite of a lesson
and not a dynamic `fmt`/interface ABI. It neither admits `%s` on these new
values nor changes any `panic(error)` behavior.

Selection requires a real direct opaque stock `fmt.Println` expression
statement; no captured result, spread, first-class/shadow call, closure,
test body, fixture alias, method body, generic instantiation, or rebuilt
fmt. Every argument is a supported builtin bool, string, or integer other
than uintptr, or a package-local defined-integer value with a proved
direct `String() string`. Pointer dispatch, competing `Error` or `Format`
hooks, or an effectful or potentially panicking String method remain
unsupported. The exact by-value method body must return a constant string
or the independently proved read-only literal table indexed by that
same receiver object, with no other statements.

Stage all original operands left-to-right before rendering bytes. For
multi-arg expressions with calls, reuse existing canonical scope rules
for stable locals/constants or same-package direct calls over them, and
preserve the shared call/trap and byte-capacity safety fences in newly
admitted graphs. One whole line writes raw Go string bytes after all
the operands and total renderers complete; fmt byte count/I/O errors are
not observable because the site is an expression statement.

Replay with `verify-nominal-stringer-stdout.sh EXACT_GO2RUST`. Includes
an actual map-backed and a distinct constant Stringer, byte-exact raw
strings/missing result plus effectful *argument expressions*, code shape
showing evaluation before dispatch/writes, original Go vs Go-free Rust
debug/release, and eight separate refusal controls. No compiler or native
workload was built/run in this source-only packet. The unchanged Enums
lesson remains excluded pending both a scoped `fmt.Errorf("%s", …)`
bridge and the true terminal stock text-error panic frontier.
