# Readable Rust output: acceptance and manifest consumers

Run from the repo root, using an already built compiler and pinned native toolchains:

```sh
python3 -B tooling/readable-layout/verify.py /path/to/go2rust \
    --go /path/to/go1.26.3/bin/go --cargo /path/to/rust1.93.1/bin/cargo
```

Use `--legacy-only` on a pre-feature compiler, or `--baseline /path/to/old-go2rust`
to compare unchanged legacy output to an actual earlier executable. The tool does not build a Go
compiler, fetch packages, write to original source, or create checked-in
goldens. It compiles and runs the checked-in small fixture in temporary scratch.

| Contract | Witness |
| --- | --- |
| Legacy remains compatibility mode | CLI default and explicit `legacy` produce identical bytes for both selected graphs. |
| A Go file always has its own Rust counterpart | Existing `go2rust-manifest/v1` bytes/paths/roles agree across modes; SHA-256 checked against each exact input. No addition to the canonical file schema. |
| Scope and names are typed, not text replacements | Two identically named packages `east/shared`, `west/shared` and matching `Count` calls return different values. Cross-file private `code` uses the readable package path. Public, private, parameter and local spellings are distinguished. `APIValue`/`ApiValue` collide by snake case, `match` is a Rust keyword, local `APIValue` intentionally shadows the function, and a nested `match` shadows its enclosing binding. |
| Layout metadata identifies the real Rust | Package module declarations, emitted definitions/calls, strict unique file/module records and physical Go declaration name positions are checked against checked source. Leaf names remain readable. |
| Mixed tests keep their real Go identities | Same-package test calls private function; external Go variant imports its owner with an alias and sees symbols exported **only in the augmented test package**. Both original roots must run and pass in Rust, not just have an emitted counterpart. |
| Determinism | Recreating the graph under a different absolute directory and in reversed file creation order gives identical generated files. Already overlapping package names remain stable when including the fixture's tests. |
| Go-free target is real | Real Go command stdout/stderr/status and tests are run first. Then both Go input trees are removed; the compiler is not called again. Rust debug/release build and run with no Go in PATH, isolated target dirs, offline and locked, and actual command stdout/stderr/status is compared. |
| Profile boundary | The fixture is ordinary scalar code only. It is not proof of adapter-rich, unsafe, unported, whole-tree or performance parity. |

## Migrating verifier scripts

The files' old physical mapping `src/ported/…` stays. Do not rewrite archived
evidence, previously qualified SHA values, or legacy byte-sensitive verifier
scripts merely to exercise an opt-in layout. A lexical scan of 437 tracked
`verify*`/`replay*` Python or shell scripts found 7 recognizable hardcoded
`groups/…` path patterns, 107 hashed package selectors, 164 literal `g_…`
tokens and 194 `src/ported/…` references (overlapping). This is a migration
inventory, not 265 confirmed failures: some are expected-code assertions, some
are benchmark/example wrapper imports, some inspect only physical output, and
some pin artifacts intentionally.

For layout-neutral checks, resolve counterparts through the existing manifest:

```sh
python3 -B tooling/readable-layout/manifest.py ./out file internal/store/store.go
```

For readable-layout bridge callers, resolve import, leaf module and function
through the versioned readable sidecar rather than recreating escaping or hash
rules in scripts:

```sh
python3 -B tooling/readable-layout/manifest.py ./out package example.org/project/store
python3 -B tooling/readable-layout/manifest.py ./out module internal/store/store.go
python3 -B tooling/readable-layout/manifest.py ./out symbol internal/store/store.go Read --line 12
```

`file` works with either layout; the other commands intentionally require the
sidecar. Paths printed by `file` are relative to the output root. Symbols use
physical (not `//line` rewritten) Go file and byte column. Ambiguous values are
errors, never silently the first matching name; use the line/column options
where necessary. Consume package and symbol names independently before using
a qualified Rust path. A source verifier must still check the operation or its
behavior; replacing `grep p_…` with a different string is not semantic proof.
