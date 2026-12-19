# Scoped scalar printing and type switches

Two independent lowerings tested with unchanged spans pinned to the Go by Example Switch source and separate Go controls. This is not yet the whole Switch program: ordinary local clock support is not in this patch.

- Scalar fmt.Print: only supported typed scalars; evaluates actual operands once, left to right, before emitting raw final bytes; no newline and spaces exactly between adjacent non-string operands. Ran the original prefix excerpt plus raw, builtin byte/rune and evaluation-order cases, and compile-only scope refusals.
- Closed scalar type switch: seals local call sites and case-binding types, dispatches by nominal builtin Go tag, prints actual canonical type names, and handles no-default without fabricated output. Ran the original classifier span plus independent nil, alias, multi, unmatched and raw controls, and eight valid Go refusal shapes.

Pinned Go 1.26.3 and Go-free Rust 1.93.1 debug/release matched the qualified cases. Generated Rust and replay evidence accompany both. Compiler commit c786696aa50be08ab48752a0bc273a240e20b72f/tree 1655174faf45ec42fcee5a0e579775d896360938.
