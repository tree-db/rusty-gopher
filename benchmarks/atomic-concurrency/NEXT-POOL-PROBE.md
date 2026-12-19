# Next probe: productive, reused CPU workers

Design only. Do not infer these results from the atomic baseline.

Use independent finite integer jobs with a deterministic typed output
`(job_index, value)` and no per-job log, sleep, shared counter or mutable
shared state. Give jobs unequal run costs to exercise actual scheduling.
Compare exact outputs by ID, then checksum the resulting ordered vector;
do not assume dequeue completion order is deterministic.

First prove a narrow shape with one owner, fixed W workers, a single jobs
channel close, no send after close, exactly one result per accepted job,
and a deterministic join after all results have been drained. To avoid
proving arbitrary bounded-buffer progress in the first packet, size the
results channel to the known finite run or drain it concurrently under a
simple checked invariant. Keep the physical queue ordering, close/drain
rules, and per-job observable values; don't silently lower to index
partitioning or drop a shutdown wait.

Benchmark the identical byte/CPU work with a single worker, W fresh
workers for every batch, and W workers reused across all batches. Keep
submission topology, number of jobs and results, and backpressure
controls explicit. Include one start-only control, a few expensive jobs
and many cheap jobs at similar total useful work. Separately measure
startup, repeated work and final drain once in-process markers are admitted;
outside-process measurements remain explicitly process-inclusive.
Measure wall time, total thread/process CPU and OS scheduling on the
same isolated one- and multi-core masks. Require every admitted Go and
actual Rust run to return the entire expected result sequence, catching
lost, duplicated, or prematurely drained jobs.

Only after a narrow typed form is admitted should we change or compare
runtime scheduling. The existing sleeping Go by Example lesson is a
separate correctness witness and should not be modified.
