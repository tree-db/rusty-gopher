# Matched fixed-worker process counters

[Hosted run 50558726902](https://github.com/tree-db/rusty-gopher/actions/runs/50558726902) verified generated Rust and native Go workloads against the pinned prior benchmark receipt before collecting process counters. Tested synthetic commit d78b4eed60d57fbd08b4029d3ecdc08a9efcbad5, tree cac61a49c62d94e2441efb1f8ead90af07065a71. The artifact archive and inner profile SHA-256 were independently verified.

The matrix has 32 separate single-CPU child-process observations; each checked one warmup and 32 measured driver iterations, but the drivers' internal stopwatch data are discarded for this report. Routine usage includes process startup, warmup and result checks. Per-executable median voluntary context switches:

| Workload | Go fresh | Go reused | Rust fresh | Rust reused |
| --- | ---: | ---: | ---: | ---: |
| Idle | 10 | 7 | 273 | 34.5 |
| Fine | 29 | 30 | 1,332 | 9,422 |

Fine-case reuse doesn't behave like idle-case reuse. The eligible Linux perf events were all unavailable, so these are direct child process counters, not stack samples or time attributed to a particular queue lock. No fresh end-to-end timing ratio is claimed. A narrow input-queue handoff experiment can test the cause without changing the default execution model.
