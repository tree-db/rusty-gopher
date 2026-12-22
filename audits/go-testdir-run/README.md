# Pinned official Go testdir behavioral cohort

Go 1.26.3 source commit `2dc996f71b0ebafb77e64433e58333e049488a3c`. The [stock testdir harness](https://github.com/golang/go/blob/2dc996f71b0ebafb77e64433e58333e049488a3c/src/cmd/internal/testdir/testdir_test.go) supplies the first gate: run every selected original plain `// run` case on Go, using its original expected combined stdout/stderr. No source or expected-output bytes are edited. All accepted inputs run via one exact Rusty Gopher CLI into native Rust with debug/release builds, and no Go source or Go executable at native runtime. Each build starts with an empty target directory and must list the exact mapped Rust source in the linked executable’s rustc dep-info before it can run. Dep-info also lists data reads, so a separate disposable build inserts a fresh Rust compile-error marker into the mapped leaf and requires the exact compiler diagnostic and source span. Mutant code is never run or archived as the genuine result. Raw split streams and status are checked independently. A timeout preserves each completed stage and the timed-out stage’s partial process receipts. A Go testdir pass is not a Rust pass.

Initial exact baseline `1a45fcf099eefdb9bc0333cdf3e93a79262ca375`: 26/26 official Go passes, 0/26 Rust matches (all clean pre-output compiler refusals), without counting five withheld source-hashed cases. The independently fixed six-case supplement starts at 3/6 Rust matches; neither list estimates all Go support. Compiler-specific flags and directives, OS/network effects, and the 85 Go by Example examples are not this cohort. Only the declared plain subset is executed. This coverage job does not fail for recognized unsupported-language refusals, but malformed receipts, timeouts, and infrastructure outcomes must not look like coverage.

Locally use Go 1.26.3 Linux/amd64/v1 and Rust 1.93.1 after building the exact compiler:

```sh
python3 -IB audits/go-testdir-run/run.py --manifest audits/go-testdir-run/cohort.json --compiler /path/to/go2rust --compiler-revision "$(git rev-parse HEAD)" --out /tmp/official-go-replay --jobs 2
```

Each qualification runs stock Go testdir fresh and checks its uniquely successful package and selected subtest events. Saved JSON logs are audit artifacts, not inputs to a qualification. The report gate compares all selected and unexecuted holdout IDs to the checked-in manifest, including selected cases the translator refused; it also checks source and expected-output hashes. The required pass floor includes `helloworld.go` in the supplement: both Rust profiles must match the nonempty official combined output and Go's split streams. This is a regression gate on existing behavior, not an additional coverage pass. Tracks #391 under #390.

### Optional nested-operand control

`verify-bug281.py` qualifies untouched `fixedbugs/bug281.go` separately from
both census manifests. It pins the whole Go source and requires its one stock
testdir subtest, then proves exact direct streams in native Go and Go-free Rust
debug/release. A separately run wrong-expectation mutant emits the diagnostic
the original must not emit. The authored call-order control tests once-only
array-return and index calls; the guarded compound variants explicitly remain
unsupported. Neither the mutant nor the controls count as original passes.

```sh
python3 -IB audits/go-testdir-run/verify-bug281.py --compiler /path/to/go2rust --compiler-revision "$(git rev-parse HEAD)" --out /tmp/bug281-replay
```

Run on the pinned Linux toolchains above. This is a local sampled qualification:
one selected testdir invocation and three independent debug/release native replays
(with source-link compile probes), not an extra default CI job.
