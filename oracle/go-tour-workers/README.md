# Pinned unchanged Go Tour goroutines executable

- [Upstream source](https://github.com/golang/tour/blob/32dc98293039864d9aa3abaee017588d00a77a05/content/prog/tour/goroutines.go), Git blob `0e7be4c017c98e2c3ccb893b706c35b5619920ef`.
- Source SHA-256: `ffe01a611a5c8eb0de1bdc92eb6ad48149e3407fbbbd120b73f5d077a82393ca`.
- Real Rust OS threads for bounded closed workers. Synchronous calls complete in source order; detached workers are not joined on process exit. The verifier checks complete synchronous output and only a prefix of each worker’s output, without pinning a global interleaving. This is not general goroutine, channel, or scheduler support, nor a Go by Example coverage row.
