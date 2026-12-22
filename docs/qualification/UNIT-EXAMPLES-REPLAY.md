# Test-root selection without editing Go files

Use this when you want the original unit tests and stdout examples, but not
benchmark workloads or fuzz targets. Fuzz seed runs are also omitted. This is
a different coverage claim from the default `--tests include`. It does not
change the supported test bodies or enable any new benchmark API.

Run this on Linux/amd64 with Go 1.26.3 and Rust 1.93.1.
`GOENV=off` keeps saved `go env -w` settings from overriding the
pinned profile.

```sh
(
  export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 GOFLAGS= GOEXPERIMENT=
  export CGO_ENABLED=0 GOWORK=off GOTOOLCHAIN=local
  go build -o /tmp/rusty-gopher . &&
  /tmp/rusty-gopher translate --source upstream/go-varint-v007 --package . \
    --tests unit-examples --append-profile go1.26.3-linux-amd64-v1-heap \
    --postprocess none --out /tmp/varint-rust &&
  cargo test --locked --offline --manifest-path /tmp/varint-rust/Cargo.toml
)
```

The compiler loads and type-checks the complete original Go test build before
selecting roots. Every active Go file retains its Rust counterpart, even if
its only function is an omitted benchmark. It still checks every import and
every non-root declaration: helpers, types, and initializers are not pruned.
Imports used only by omitted roots may still initialize a Go package. Their
presence is therefore still subject to the existing port's import and
initialization restrictions. Custom `TestMain(*testing.M)`, unmodeled
initialization, and references to omitted roots in retained code do not get
silently discarded.

`go2rust-test-selection.json` records each recognized root's original file,
physical line, package, kind, selection status, and any reason for omission.
The separate file manifest records original source hashes. Runnable examples
still require a supported ordered `Output:` assertion; an empty one is an
assertion, and a comment-free documentation example is not a test.
With `--tests unit-examples`, repeat `--omit-example-root ExampleName` for
specific runnable examples you explicitly do not want to translate. This can
be combined with `--omit-unit-root TestName`. Both flags name exact Go roots,
not files or regular expressions. An unknown or ambiguous Example is an
error. The receipt marks this opt-in as `root_only: true`: only named roots
and the mode's usual benchmark/fuzz roots can be removed. The compiler still
checks every original file and import, and retains all helpers and
initializers. If retained code calls an omitted function, selection fails.
Combined omission preserves the existing exception for an otherwise-unused
import already initialized by Go's stock test harness, but only for the
exact binding used by an explicitly omitted unit. An Example-only binding
does not qualify. Report a selected-root pass as such, not as an all-tests
package pass.

`--test-file` remains for whole-file `--tests unit` selection. For supported
fixed-count benchmark workloads keep using `--tests include --bench-replay N`.

## What runs

[Go-varint v0.0.7](../../upstream/go-varint-v007/) translates both unchanged Go files
and runs all nine original units in [the complete Rust crate](../../generated/go-varint-v007-unit-examples/).
Both benchmark bodies were in the same Go test file as the units. Their
[omission receipt](../../generated/go-varint-v007-unit-examples/go2rust-test-selection.json)
names them. This is distinct from the
[fixed-count workload replay](GO-VARINT-V007-REPLAY.md), which keeps them.

`bash scripts/verify/verify-unit-examples.sh` checks both Go-free Rust profiles, the exact
registered/unit/example names and hashes, unchanged output on a repeated
translation, and a deliberate wrong-stdout mutation. It also runs the
original Go tool's `test_skip.txt` fixture (two unit tests and one stdout
example) and controls for regular and external roots in the same build,
fuzz-seed omission, test-only imports, and initialization/refusal paths.

## No-edit stock Go pilot

Both Go commands passed on the same 16 untouched Go 1.26.3 packages:
ordinary `go test` and `go test -run '^(Test|Example)'`. With the pinned
external-Examples compiler base and no changes to their source, the
explicit selection moved past all nine benchmark-first diagnostics.
Default exit statuses and first diagnostics were identical to the prior
compiler on all 16 packages. No extra dependency selections or capacity
profiles were supplied. **Neither mode completed a Rust port of any of these
16 packages.**
The first remaining blockers after selection were:

| Packages | First remaining blocker |
|---|---|
| `archive/tar`, `container/heap`, `net/url` | Ordered Example reachability guard sees map traversal. For example, `net/url.Values.Encode` sorts the keys after collecting them, which the current guard does not prove. |
| `encoding/base64` | Unsupported `internal/byteorder` import. |
| `encoding/hex` | `slices.Grow` needs an explicit pinned append profile when Go capacity is observable. |
| `math/rand/v2` | Real `ExamplePerm` uses `Unordered output:`. |
| `path` | `TestJoin` spreads a nested table's string slice into a call. |
| `regexp` | A nested table row combines string, int, and slice fields. |
| `sort` | A retained, no-result test callback over `Interface`. |
| `compress/lzw`, `encoding/binary` | Existing test closure/handle restrictions. |
| `math/bits`, `path/filepath`, `strconv`, `strings`, `time` | Existing rebuilt test dependency graph restrictions. |

The two encoding packages previously stopped at a generic-function-value
diagnostic; their changed first blockers come from the newer compiler base,
not test selection itself. These are first diagnostics, not an estimate of
how much work remains per package.
