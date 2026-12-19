# Stateful Goroutines: real requests, replies, and owner state

The unchanged example and renamed held-out shape ran in pinned Go 1.26.3 and Go-free native Rust 1.93.1 debug/release. The two operation counts are live scheduling observations, not matched numerical outputs or a performance comparison. Each actual unchanged mode demonstrated both lanes progressing within the bounded campaign. The driver independently checks format, time window, count bounds and source identity.

The causal checks cover per-lane FIFO, shared map state, request-specific unbuffered replies, no owner advance past a withheld reply, and counting only after receipt. Six targeted runtime unit mutants and a compiled executable that prints fake zero counts were rejected. Eight original-derived valid Go fixtures refused atomically, with the same established fallback diagnostic. Archived diagnostics replace only the private scratch work directory in compiler logs; executable stdout/stderr is retained as observed.

Compiler source 2791b8aba1564f2bf812db6bce9ff4525d2eb387, tree b5fd478cbe811b623352640b0eaf98ef64890478. Pure verifier corrections were made after build for exact fallback diagnosis and log normalization. This is a scoped typed graph, not unrestricted Go select, goroutine lifetime, randomized sequence, or scheduling-distribution parity.
