# Resolved initial native compile failure

The original Go reference ran, but the first emitter wrote an expression of
the form &[…].to_vec(), yielding a reference to a Vec instead of an owned Vec.
Rust E0308 stopped that verifier before the held-out or refusal rows.
The repaired compiler parenthesizes the borrowed slice before converting.
The exact initial diagnostic and frozen hashes are below. The final source
was rebuilt and replayed from scratch; the positive proof uses only the
actual repaired transpiler output, never a hand-edited Rust crate.
