# Closed stateful owner: Go by Example

This is whole-command typed lowering for a private request/reply owner, not a
general Go select, scheduler, or `math/rand` implementation. The unchanged
[Go by Example: Stateful Goroutines](https://gobyexample.com/stateful-goroutines)
example (Mark McGranaghan et al., upstream CC BY 3.0) is pinned to
`0383d41ee84bd75e07cd5603944af1613477f421`, path
`examples/stateful-goroutines/stateful-goroutines.go`, blob
`06aa9c92102a1c8b948a2f14fe502f630b066b1c`, SHA-256
`104f19e04dc0e2e6a0edc4d5be5158217005d13eb074459d63d221412503d857`.

## Qualification boundary

- The complete typed single-file command verifies genuine stock `fmt`,
  `math/rand`, `sync/atomic` and `time`. The source has two private record
  shapes and two distinct unbuffered typed request lanes. The handler owns
  an empty int/int map. Its read is the exact request key, yielding Go's
  zero for a missing entry; the write sets exactly that key to the exact
  supplied value before acknowledgement. Different supported names, import
  aliases, bounds, worker counts, sleeps and print order are source-driven.
- Each producer issues one request at a time. The two FIFO lists are blocked
  senders, not buffered sends; only the owner selects and removes one
  waiting request. When both lanes can receive, choose a ready arm with
  runtime randomness. The producer cannot run past its own zero-capacity
  reply, and the actor cannot advance before that rendezvous. There is no
  externally observed intermediate state between the original send and
  reply receive. Distinct replies never share a mailbox. Each source atomic
  increment happens only after its corresponding reply; each main load
  happens separately at its original position before printing.
- Every request key/value is generated at runtime in the exact positive
  source `Intn` bounds. The proof requires request fields, private map, and
  reply values to remain unobservable other than completion, so native
  entropy-seeded sampling suffices. This does not reproduce Go's global RNG
  stream, GODEBUG-specific seeding, exact schedule, throughput, or
  scheduling distribution. No deterministic transcript or synthetic timer.
- Worker sleeping and the final main sleep are real. There are at most 128
  producers, one outstanding request per producer, and at most 4096 map
  keys. On return from ordinary main, detached worker threads are terminated
  by process exit, not joined or drained. Profile assumes enough local
  resources/threads, ordinary writable stdout and the pinned stock tools.
- Buffered channels, externally visible replies, competing done/default
  cases, alternative state transformations, other goroutine effects,
  joins and arbitrary time/atomic/legacy-rand calls are not admitted.
  Existing otherwise-unsupported input must still refuse before emitting.
  Stock Go source pins are recorded in `go2rust-stateful-owner-profile.json`.

## Replay

With pinned Go 1.26.3 and Rust 1.93.1:

```sh
python3 scripts/verify/verify-gbe-stateful-goroutines.py /path/to/go2rust /path/to/pinned/gobyexample /new/evidence
```

The verifier builds and executes the unchanged command in native Go and
Go-free Rust debug/release. It separately validates exact raw label/order and
status, and conservative counts derived from the live process interval and
worker spacing. Per-run counts are deliberately not compared literally.
On a runner with sufficient resources, the original must show at least one
observed completion in each lane across at most three isolated runs per
mode. An exhausted attempt budget is a failed qualification (not a claim
that the language forbids zero progress under scheduling starvation).
A renamed heldout reverses output and keyed initializer order, aliases stock
imports, uses different live bounds/worker counts, and emits an invalid
UTF-8 label. Finite native tests verify missing keys, updates, private reply
routing, per-lane FIFO with both lanes ready, and counting only after reply.
The actual stdout path loads distinct live counter values, independently
checked with controlled atomic snapshots and raw byte labels.
The withheld-reply test sees real dequeue, then requires an unbuffered reply
and no owner advancement until the reply is taken. The independent finite
Go oracle checks misses, updates, reply values and completion gating.
Eager-count, dropped-update, reader and writer LIFO, buffered-reply, and
fake-positive-count mutants must fail their particular native tests; a compiled zero-count
mutant must fail the same original-command progress predicate. Eight Go-valid negative
sources are built, never executed, and must atomically refuse translation.
The verifier saves unmodified full generated crates, raw output and receipts;
the Rust runs use a PATH without Go, after their original Go inputs and
reference binaries are deleted; Cargo is offline.
