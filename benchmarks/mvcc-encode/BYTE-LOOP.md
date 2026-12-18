# Don't clone the output-slice header on every escaped byte

TreeDB's scalar MVCC encoder ranges over the input once. It appends a normal
byte or two bytes for a zero to `dst`. The original Rust kept cloning the
slice's reference-counted header before immediately writing the new header
back into the very same variable. This was reference counting, not a copy
of the buffer. Moving the header preserves the same shared backing and the
same Go growth operation. It avoids that per-byte work.

The compiler recognizes a typed signature with two byte-slice parameters
and a single unnamed slice result. Inside an input-byte range, only simple
self-assignments to the first parameter with 1–2 operands (constants or
the actual range-value binding) qualify. No named result, closure, defer,
goroutine or address-taken variable is admitted; operands cannot read the
output header. Existing copies of the slice may still share its backing.
Other appends keep their existing lowering, even in the same function.
This changes exactly two lines of the generated production MVCC crate.

**Whole public encode, one pinned CPU, 16 interleaved runs.** The starting
compiler already has both namespace and timestamp allocation fixes. The
table gives per-call medians (ns) and the median **within-round** candidate /
baseline ratio. The candidate and baseline both allocate zero times in the
spare cases and twice on forced growth. No allocation reduction is claimed.

| Workload | Go | Generated before | Generated after | Paired ratio | Times faster |
|---|---:|---:|---:|---:|---:|
| 8-byte key, spare capacity | 30 | 378 | 322 | 0.819 | 14/16 |
| 64-byte key, spare capacity | 148 | 1746 | 1337 | 0.759 | 16/16 |
| 8-byte key, forced growth | 148 | 408 | 371 | 0.897 | 12/16 |

Prefix-only / no-data controls do not execute the byte loop; their paired
ratios ranged from 0.779 to 1.062. Don't count those as wins, or interpret
the difference between earlier machines/runs as another improvement. The
generated 64-byte encoder is still roughly 9× the original Go elapsed time.
[Raw samples](recorded-loop/raw.csv), [toolchain and digests](recorded-loop/environment.json).
Generate new evidence with the usual mvcc-encode driver, using
`--rounds 16 --scale 0.35` in addition to baseline/candidate/output arguments.

The timed candidate preceded a cost-neutral compiler source cleanup: an arity
check now precedes construction of its comparison type. The full generated
MVCC production crate was verified byte-identical before and after that cleanup.

The timings above belong to the exact compiler pair in the recorded receipt.
This change was integrated after the separate shared endian-read optimization.
The merged-base crate includes that runtime helper change; these timings are not
a fresh benchmark of the combined compiler and should not be compounded with
the earlier allocation results.
