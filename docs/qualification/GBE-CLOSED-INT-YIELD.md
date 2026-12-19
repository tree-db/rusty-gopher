# Direct integer-yield iterators in native commands

Run `python3 scripts/verify/verify-gbe-closed-int-yield.py OLD NEW PINNED_UPSTREAM [EVIDENCE]`
with Go 1.26.3 Linux/amd64 v1 and Rust 1.93.1. The main witness is the entire
original Go by Example **Range over Iterators** command, unchanged at
0383d41ee84bd75e07cd5603944af1613477f421. No appended heap profile is needed
for the new capacity-invisible collection path.

- A validated linked-record producer must check the direct typed callback's
  boolean before reading the current node's successor. The existing shallow
  header-copy runtime is unchanged for the earlier eager linked-list path.
  The new Rust iterator owns a link but never holds a `RefCell` borrow over
  the consumer. Appending through a live alias after yield is visible on the
  next iteration, and a header rebind does not retarget the current link.
- Stock `slices.Collect` is recognized only for this finite linked producer
  at a direct authenticated instantiation. Empty is nil, not an empty
  nonnil slice. Consumers can only inspect length, nil status, or formatted
  contents. Capacity, escape, arbitrary iterators, and observable rebindings
  of the collected result are outside the proof.
- A separate capture-free producer template consists of two typed integer
  registers, one checked direct yield of the first register, and a parallel
  total integer update. The compiler accepts constant seeds and bounded
  trees of scalar constants, register identities, and integer +, - and *.
  It emits resumable native Rust state, not precomputed Fibonacci output.
  Updates run only on the following pull and use Go-width wraparound.
  A first-class, stored, or escaping producer is not admitted.
- Both new paths enter the existing range body/binding/label emitter, hence
  use its break, continue and function return semantics. The original
  `strings.SplitSeq` remains the independent stock producer.

Controls use renamed real types and fields, a live alias append after yield,
explicit/inferred stock collection, nil/length, return, continue, break, and
wrapping integer states. Separate atomic refusals check capacity, first-class
and unsupported producers, and ordinary graph-wide grouped builtin and
dynamic byte reslice checks. Outputs in both native profiles must match
the original Go binaries after source and Go tools are removed.
