# Go by Example: Enums, three independent frontiers

Input (immutable): mmcgrana/gobyexample revision
`0383d41ee84bd75e07cd5603944af1613477f421` (the frozen Go by Example corpus),
`examples/enums/enums.go`, blob `c0cf90c4211b412edde92692dad2d1df4e048944`,
SHA-256 `67a2aac8d10eed0ece95e5354dda5ca9d6e6aa0023454444562c4255d17829f2`.
The content's first observed denial on the fixed #211 audit,
on source line 43, is `static global maps support range only`. This is
not a passing lesson. Named integer scalar identity, compile-time
`iota` values, and ordinary tagged multi-label switch already have typed
lowerings on the Range-on-Structs tree; no new Rust enum is necessary.

1. **Static lookup (this source candidate).** Admit only a private,
   package-local exact literal `map[DefinedInteger]string` with constant
   integer keys and exact builtin string values. Whole-binding typed scan
   must conclude all uses are direct reads, including the comma-ok result,
   by rejecting reassignment, `delete`/`clear`, map alias creation/escape,
   iteration, and index assignment (including range-assignment targets).
   Key expression runs exactly once before the table read. Presence with
   an empty string is distinct from absence. The existing Vec-of-pairs
   global representation and clone of immutable string views suffice;
   no general dynamic/ordered map addition and no new name convention.
   Opt-in is discovered before emission for the grouped builtin and
   sibling/order fences. Existing string capacity proof is consulted.
   Source/static checks only; native verification is pending
   (`verify-static-nominal-string-map.sh EXACT_CANDIDATE_GO2RUST`).
2. **Statically proved integer Stringer, both closed callers (open).**
   Accept `func (x T) String() string { return table[x] }` only where
   the typed proof from step 1 approves this exact read, the index is
   the actual by-value receiver, signature is exact, and the physical
   method belongs to Go production code in the same emitted package.
   Do not widen to arbitrary receiver methods. A competing `Format` or
   `Error` must still refuse unless its precedence is separately modeled.
   Invoke only after all `fmt.Println` arguments are staged, reusing
   the existing exact stdout identity, production closed-call selection,
   scalar method symbol and byte writer. The current record formatter
   deliberately excludes named integers; diagnostics' closed scalar
   Stringer proof is test-only and does not prove this table read.
   Reuse the exact same proof for `fmt.Errorf`'s bare `%s`, which already
   emits raw bytes for an accepted Stringer. Preserve Stringer versus
   underlying-number semantics for numeric verbs and named pointer,
   side-effectful receiver, and Formatter declines. Validate with a
   Go oracle: pure value Stringer including missing key; distinct test
   that proves stdout defers formatting until sibling arguments finish;
   `Format`/`Error` competing methods; and a String method that panics.
3. **Terminal error panic (open, not permission to edit the example).**
   The default branch forms builtin `panic(fmt.Errorf("unknown state: %s",
   s))`. Existing runtime arithmetic and named-string panic payloads
   do not implement this stock error's dynamic identity, and emitting
   `panic!(display)` would break observer/recovery semantics.
   Conservatively qualify only an exact directly constructed text-error
   payload with no wrapping and a closed no-catch/no-defer main graph,
   or extend genuine typed recovery/payload support separately. Do not
   trust a syntactic default being unreachable: defined integers can
   hold everything in the underlying domain. Independent Go controls:
   (a) unknown value from the same transition code actually panics and
   has a byte-exact payload; (b) deferred Go recover observes `error`, not
   `string`, so the no-recover subset must refuse that otherwise-valid
   graph before publication; (c) `panic(nil error)` and wrapped error
   payloads stay refused; (d) early stdout remains distinct from panic
   text and do not require host Rust stack/source names to mirror Go.
   Original pinned lesson then needs Go and Go-free Rust debug/release
   byte match (expected successful stdout: `connected\nidle\n`) plus
   separate explicit invalid-state witness.

Do not count the lesson from the next diagnostic moving. Keep older map
and formatter guard controls and original lesson bytes unchanged.
