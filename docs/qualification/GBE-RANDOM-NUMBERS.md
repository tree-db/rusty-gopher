# Random Numbers with native entropy and exact seeded PCG

This default-admission candidate targets the unchanged [Go by Example
Random Numbers lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/random-numbers/random-numbers.go)
on stock Go 1.26.3 Linux/amd64-v1. It is a typed closed straight-line
ordinary command proof, not general `math/rand/v2` or a cryptographic API.

* Stock `IntN` with a proved positive bound and stock `Float64` sample
  real Linux OS entropy in generated Rust. The bounded integer sampler
  discards incomplete groups rather than introducing modulo bias.
  Global draws have the same value domains as Go, not the same stream;
  there is no claim about Go's internal source, seeding, or exact
  nondeterministic values. A readable Linux entropy device and writable
  stdout are required. No external process, registry dependency, or
  Go runtime is called by the generated program.
* Genuine staged `NewPCG` and `New` locals reuse the existing native PCG
  state and exact Go reduction. Aliases and multiple Rand wrappers over
  one proved source share state; independently constructed sources do not.
  Supported seeded methods are `IntN`, `Uint64` and `Float64`. Old nested-only
  PCG commands keep their existing emitter.
* Scalar `fmt.Print` and `fmt.Println` in this closed body evaluate all args
  before one write and use the existing exact Go shortest binary64
  formatter. The narrow floating expression scope is typed addition,
  subtraction, and multiplication on the pinned target. Mutation,
  escaping or first-class sources and function values, callbacks,
  arbitrary imports, and unproved positive bounds stay out of scope.

    python3 -I scripts/verify/verify-gbe-random-numbers.py EXISTING_COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE

The verifier runs all five lines of the original in pinned Go and
Go-free Rust debug/release and repeats each independent process six times.
It checks domains and variation for global draws; only the last two seeded
rows are compared byte-for-byte between processes or languages. A
deterministic 130-row control checks shared PCG state, integer reduction,
floating conversion and raw formatting exactly. A separate four-row
positive control distinguishes Go constant underflow to positive zero
from negative zero produced by runtime multiplication. Its JSON receipt,
Go/Rust stdout and complete emitted crates are retained, along with six
compile-valid atomic refusal results. This is not a statistical quality
test or a cryptographic claim.
