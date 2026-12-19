# Goroutines: original lesson and held-out detach control

The original lesson source is unchanged (SHA-256 recorded in the receipt). Its synchronous prefix must finish before any worker output, each worker retains its own output order, and main returning does not join workers. Output can interleave. A worker can print after the main thread prints “done,” or can lose its suffix because the process has exited. The verifier compares allowed observations rather than imposing one chosen schedule.

The independent held-out command uses malformed bytes and a delayed worker, and checks actual process exit without waiting for that worker. Five valid Go programs outside the proof are refused without generating a crate. These are bounded, capture-free workers and writable standard streams on the pinned Linux/amd64 setup, not general goroutine or closed-FD/SIGPIPE parity.

Reproduce with `python3 verify-detached-print-workers.py GO2RUST UPSTREAM_GOROUTINES_GO NEW_EVIDENCE` from the repository root. Native builds of the emitted source run with no Go tool on PATH. Wall times in the receipt are for test constraints (real sleep, no accidental join), not a throughput benchmark.
