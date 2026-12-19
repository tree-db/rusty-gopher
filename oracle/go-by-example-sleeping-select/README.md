# Native sleeping Select lesson

The unchanged Go by Example Select command at `0383d41e` maps
`select.go` to `src/ported/select.rs` and passes actual Go 1.26.3 and
Go-free native Rust 1.93.1 debug and release on Linux amd64-v1. Four
Go runs and two per Rust profile each printed both source-tagged
lines once, with status 0 and no stderr, using actual sleeps and
unbuffered rendezvous (the test requires at least 1.98 s wall time).
The comparator allows either valid delivery order; exact observed
orders and raw transcripts are archived. It does not claim fairness,
identical scheduling distributions, or arbitrary select support.

The shape is one bounded, closed command whose independent private
senders each deliver one tagged message. The generated channel-output
module must be present and is archived alongside the full emitted
Rust. Go-valid shared-producer, buffered-channel and under-consumed
variants were built in Go and then rejected atomically by the
transpiler. This is not general goroutine, time or channel support.
Stream fidelity concerns writable standard descriptors.
