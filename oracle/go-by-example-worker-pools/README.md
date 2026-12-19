# Unchanged Go by Example Worker Pools

The unchanged example at upstream commit
0383d41ee84bd75e07cd5603944af1613477f421 and the mechanical adaptation
are attributed to Mark McGranaghan, licensed CC BY 3.0 Unported.
Original: https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/worker-pools/worker-pools.go

The native Rust program uses real scoped threads and a shared FIFO with
a mutex and condition variable. A typed proof bounds both queues by at
least the total job count, so these sends cannot block for capacity.
Closing jobs wakes all consumers; consumers drain queued jobs before
observing closure. The result queue is received exactly once per job.
The language still does not lower arbitrary goroutines or MPMC use.

Qualified via 24 actual stock Go and Go-free Rust executions across the
original and an independent aliased, result-printing control. The
oracle checks per-worker FIFO order, exactly-once causal start and
finish, actual sleeps, and matched result sets without requiring the
same cross-worker schedule. Two queue runtime units pass in each Rust
profile. The old translator and six out-of-scope inputs refuse before
publishing any output, with exact diagnostics. Seven nearby already
qualified lessons still emit byte-identical Rust.

    python3 -I verify-native-worker-pool.py UPSTREAM OLD NEW NEW_SHA OUT
