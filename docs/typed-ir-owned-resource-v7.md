# Explicit owned resource adapters (first v7 profile)

This is a deliberately narrow extension to the typed-IR manual adapter route.
It lets an ordinary generated command call a separately authored Rust state
implementation through an actual checked Go constructor, direct pointer
receiver methods, and an idempotent retirement method. The source owner
record's private layout is intentionally opaque; it is not emitted as a
second Rust copy of the original representation.

Use a fresh output with `--backend typed-ir --tests omit --postprocess none
--manual-adapters MANIFEST`. This first version requires the fixed ordinary
cache-only Go 1.26.3 Linux/amd64/v1 profile. The closed manifest
`go2rust-manual-adapters/v7` explicitly pins one checked resource TypeSpec,
the separate manifest-relative Rust state asset, every selected declaration/file/body/typed ABI,
and every actual initialized source error root. The one shared hand source is
copied into `src/hand_operations.rs`. The compiler creates
`src/generated_resource.rs` (source error roles), one typed
`src/manual_adapter_N.rs` per selected declaration, and the ordinary
`go2rust-manual-adapters.json` receipt. Original generated source counterparts
and caller code remain in their normal paths.

Supported source shape is a non-generic original named record, a direct
pointer-returning constructor with a fresh allocation on each successful
source return, read methods with the same leading nil/closed guards and a
scalar or independently proved fresh byte-slice result, and the exact
sequential idempotent bool-field retirement shape. Parameters are checked
canonical scalars or explicitly flattened direct scalar-record fields.
The command's handle use is confined to checked local direct pointer
variables, aliases, nil/identity comparison, and selected direct calls. A
hand result role is mapped to the actual initialized source error slot,
not recreated from the text. Nonselected/error/effect/runtime faults are
explicitly unsupported rather than converted into another Go error identity.

No implicit hand implementation equivalence is inferred from a signature,
and original selected hand-replaced bodies remain the user's semantic
responsibility. This is not a general opaque resource provider, global
or dynamic interface grant, borrowed/captured byte input or cursor ABI,
concurrent/deferred lifecycle proof, archive source grant, automatic
candidate promotion, or maintenance/regeneration admission. The existing
v1–v6 manifests retain their own independent contracts. Future resource
maintenance must extend the existing ownership/reconciliation framework
with source-bound v7 rows rather than overwrite the hand source or invent
a parallel ledger.
