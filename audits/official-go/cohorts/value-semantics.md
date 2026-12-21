# Official Go value semantics (#393)

Use source commit `2dc996f71b0ebafb77e64433e58333e049488a3c` (Go 1.26.3).
The manifest pins the original bytes, plain-run directives, output pins and
testdir harness. The four tracker candidates are accounted for before any
compiler change:

| Original | Decision | Reason |
| --- | --- | --- |
| `append.go` | Selected | Checks append contents, nil vs empty, named slice types and aliasing using `reflect.DeepEqual`. |
| `range.go` | Selected; overlap | Already selected in #391. Replayed here for a shared diagnostic, not a second coverage gain. |
| `closure.go` | Excluded whole | Makes success depend on unchanged Go runtime allocation counters across closure creation. |
| `nil.go` | Excluded whole | Uses a timed sleep to infer whether another goroutine blocked. No extracted or rewritten nil tests. |

The separate, hash-verified `mapclear.go` holdout tests map range/delete side
effects. It is not translated, executed, counted or used to tune the compiler.

## Replay

On linux/amd64 with Go 1.26.3 and Rust 1.93.1, from a clean checkout of the
revision you want to test, run:

```sh
scratch=$(mktemp -d)
GOAMD64=v1 CGO_ENABLED=0 go build -p 2 -trimpath -buildvcs=false -o "$scratch/go2rust" .
python3 -IB audits/go-testdir-run/run.py \
  --manifest audits/official-go/cohorts/value-semantics.json \
  --compiler "$scratch/go2rust" --compiler-revision "$(git rev-parse HEAD)" \
  --out "$scratch/replay" --jobs 1
```

Retain `$scratch/replay` for per-stage receipts; the runner removes its
temporary Go and Cargo trees. A zero exit can mean **clean refusal** rather
than execution; inspect `summary.json`.

## Baseline at 9f23037cfc32e6037b3c858117eae898f25a2e8b

Both original programs passed stock Go testdir and native Go. Both actual CLI
translations exited 2 with clean unsupported diagnostics before writing a
Rust project. There are **zero Rust executions** in either profile, not two
debug/release failures. See [recorded summary](value-semantics.recorded.json).

- `append.go:13:2`: unsupported import `reflect`. The call is
  `reflect.DeepEqual(result, expected)` with two interface-typed parameters.
  Existing support for direct reads of two concrete `[]int` locals does not
  cover this. A sound extension must retain dynamic types, nil/empty
  distinctions and backing-store semantics; admitting the import by itself
  establishes none of those.
- `range.go:20:1`: bounded channel proof refuses helper returns. This is
  `seq(lo,hi) chan int`, which launches the producer and returns its channel;
  the variadics mentioned in the general diagnostic are not used by `seq`.
  Moving this guard without proving the producer's lifetime and channel
  identity does not establish full-program parity.
