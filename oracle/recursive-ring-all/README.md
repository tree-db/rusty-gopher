# Unchanged complete Ring standard-library suite

Pinned Go 1.26.3 stock `container/ring` has eight original unit tests and
seven original stdout examples. In explicit `--tests unit-examples` mode
one generated Rust crate runs all 15 in debug and release without Go.
All three unchanged Go source files have Rust counterparts. No original
unit or example is omitted. Dead test-only debugging function `dump` is
listed separately in the selection manifest under `omitted_unit_helpers`.

`TestLink1` needs a plain unaliased lexical pointer read beside an exact
pointer-receiver method call; that handle binding cannot be rebound by
the call. `TestLink3` needs a lowered private test helper to receive the
result of a single exact recursive method fed by a local pointer-producing
call over stable integer arguments. The receiver handle is retained before
the inner call and the method is invoked before the helper enters. These
scoped forms do not admit dynamic receivers or arbitrary sibling effects.

The old typed private test-helper reachability proof now applies to the
explicit all-roots unit-examples build (no `--omit-unit-root` flags), after
the original Go sources have type checked. It does not drop imports,
initializers, methods, exported declarations, or reachable private
helpers. Default include behavior is unchanged. The verifier compares
repeat emission, checks the original manifest, exercises the nested
path with a matching effect trace against Go, checks an out-of-scope
dynamic receiver refuses atomically, and catches a forged nil constructor
result using the original `TestLink3`.

```sh
./verify-recursive-ring-all.sh /path/to/go2rust /new/evidence-dir
```
