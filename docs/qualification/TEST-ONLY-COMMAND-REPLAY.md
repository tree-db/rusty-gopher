# Test-only Go commands

`--package . --tests unit-examples` may translate a same-package `main`
package containing only active `_test.go` files and no `main` declaration.
Go already supplies its own startup harness when running `go test`. The
translation emits a Cargo library, with the selected source module guarded
by `cfg(test)`, so `cargo test --lib` runs the original test roots. Neither a
fake Go source file nor a Rust command entry point is generated.

`--tests unit-examples` uses the existing typed test-root selection after Go
checks the complete source graph. A registered benchmark in the same file is
recorded as excluded in `go2rust-test-selection.json`; the input file and
reachable shared functions, such as `IntMin`, remain in the graph. A retained
reference to the excluded benchmark is a refusal, not a stub. A custom
`TestMain(*testing.M)` is still refused. Other test modes keep their original
contracts, and command packages with ordinary `.go` files still require a
real `main` and get a binary target. This is a test selection feature, not
benchmark transpilation.

## Go by Example replay

Use `examples/testing-and-benchmarking/main_test.go` from [Go by Example
commit `0383d41`](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/testing-and-benchmarking/main_test.go).
The verifier uses the original file bytes in a temporary Go 1.26.3 module,
without downloading dependencies or qualifying the upstream site module. Get
those exact bytes from an existing Go by Example checkout:

```sh
git -C /path/to/gobyexample show 0383d41ee84bd75e07cd5603944af1613477f421:examples/testing-and-benchmarking/main_test.go > /tmp/gbe-main_test.go
./scripts/verify/verify-test-only-command.sh /path/to/go2rust /tmp/gbe-main_test.go
```

The verifier checks both original `TestIntMin` roots in Go and Go-free Cargo
(debug and release), original Go's five named subtests, the full selection
and file ledgers, deterministic output, and a deliberate generated mutation
that must fail both originals and report all five named subtests in Rust.
Synthetic controls separately check refusal scope and preserve ordinary
binary commands. A valid Go test with a parenthesized builtin that has no
Rust lowering must pass in Go and refuse before creating Rust output. Two
more Go-oracle controls cover a mutable dynamic string-to-byte conversion
whose spare capacity is visible through a reslice, and a call that runs
before a sibling divide-by-zero trap. The latter recovers only in the Go
oracle, so an unsupported recovery cannot mask a missing compiler guard.
The translator must refuse both unsafe shapes without publishing output.
To express the two cases with explicit semantics, use an explicitly sized
byte buffer plus a copy, or stage the call and the potentially trapping
arithmetic in separate statements in the required order. The version pins
are Go 1.26.3 and Rust 1.93.1 on Linux/amd64.
