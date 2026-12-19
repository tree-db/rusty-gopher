# Go by Example coverage on #312

This audit used one compiler built from [08215547](https://github.com/tree-db/rusty-gopher/commit/08215547cc7d6e796475d14bf7e641b33b57ea2a)
and the [85 unchanged lessons at 0383d41e](https://github.com/mmcgrana/gobyexample/tree/0383d41ee84bd75e07cd5603944af1613477f421).
Toolchains: Go 1.26.3 linux/amd64, Rust 1.93.1 x86_64 Linux GNU. The
compiler digest, pins and exact totals are in [summary.json](summary.json).

- **74/85 translated** in the default profile, with a generated counterpart
  for the unchanged pinned Go file. Ten lessons had translator refusals.
  The remaining JSON lesson could not load under the stock Go environment
  used by the harness (`encoding/json/v2` is experimental there); that is
  not a compiler verdict on JSON once the Go package loads.
- The whole-corpus native sweep built the original Go and generated
  Go-free Rust debug targets for **all 74 admitted cases**. It executed only the
  six reviewed pure cases in `safe-run.txt`; the additional runtime proof
  below is recorded separately. The [ledger](ledger.tsv) distinguishes
  inert builds from execution and exact results.
- **21 unchanged pure commands** were also freshly built and run against
  stock Go in both Rust debug and release. Their exit-0, stdout and stderr
  matched byte for byte; see [one shared output hash trio per command](pure-runtime-hashes.tsv).
  The legacy six are included in these 21, not added to them.
- **Exit**, separately, returned **status 3** with no stdout or stderr in
  Go and both Rust profiles. The pinned source only registers a skipped
  defer and exits; see [the dedicated receipt](terminal-exit.json).
  Panic was not executed by this audit.
- **Testing and Benchmarking**, separately, passed both unchanged original
  unit roots (five named branches) in Go and both native Rust profiles.
  The original benchmark is not a unit test and was not run.
- **Rate Limiting**, separately, passed the existing bounded FIFO/clock
  contract in Go and both native Rust profiles, plus two independent
  positive controls, a deterministic Rust clock-read-order observer and
  six fail-closed negatives. The
  [paired timing receipt](rate-limiting-contract.json) measures behavior,
  not throughput; independent timestamps are **not** byte-identical.

This is neither a fresh 85-case runtime-equivalence count nor a percentage
of the language. The older cumulative tally (72/85, plus Panic separately)
had different lesson-specific verdicts and is not replaced by an admission
or compile count. No unrestricted network, subprocess, filesystem or
indefinite examples were executed in this pass.

## Replay

Build once from the exact compiler revision on the pinned toolchains.
This checkout's `tooling/parallel/qualify_lane.py` can allocate the
independent worktree and caches and provide `RG_COMPILER`,
`RG_COMPILER_SHA256`, `RG_HEAD` and `RG_LANE_SCRATCH`. Use a verified
Go by Example checkout containing the upstream commit. For the 85-case
sweep and then the allowlisted batch, run the existing verifier:

```sh
p="$RG_LANE_SCRATCH"
go build -p 2 -trimpath -ldflags="-s -w" fmt errors encoding/base64 strings unicode/utf8 path/filepath sort slices maps strconv
python3 -I audits/go-by-example/replay.py "$upstream" "$RG_COMPILER" "$p/full"
python3 -I audits/go-by-example/replay.py "$upstream" "$RG_COMPILER" "$p/pure" \
  --batch all --expect-compiler-sha "$RG_COMPILER_SHA256"
```

The full sweep's `safe-run.txt` must remain restricted to the six known
programs (For, Functions, Hello World, If/Else, Multiple Return Values,
Variables). The batch's independent allowlist stays unchanged. The
remaining positive classifications use [the Rate Limiting verifier](../../../verify-gbe-rate-limiting.py),
[the original-test verifier](../../../verify-test-only-command.sh)
and the separate expected result for the pinned Exit command: build it
with normal Go, translate the original file, build generated Rust with no
Go on PATH (debug and release), and require code 3 and both empty streams
from all three executables. Use a new output directory and a bounded run
for each opened executable. The 85-case legacy sweep does not otherwise
prove release builds for the excluded cases.
