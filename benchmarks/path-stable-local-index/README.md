# CPU cost of direct local string indexing

The generated compiler keeps normal Go bounds checking and avoids a reference count update at each byte lookup only when the local string cannot be rebound, captured or addressed and the typed index calculation cannot affect it. No changes to the Go path source, string capacity, or allocation policy.

[Seven paired rounds](recorded/paired-epyc-9v74.txt) from pinned CPU 0 (EPYC 9V74) compared Go 1.26.3 with old and new generated Rust 1.93.1. Canonical 40.084/172.622/115.254 ns; dirty 158.684/307.182/200.771 ns; long 1.326/10.028/8.661 µs; malformed 139.504/248.551/185.576 ns. Rust sped up on these cases but did not reach Go. This is observational local wall time, not a CI threshold. The strict stock Path replay compares the unchanged Go and native Rust across more than 18,000 probes, including Ext.

Generate old and new crates with the pinned stock Path flow, `translate --source "$GOROOT/src" --package ./path --stock-stdlib --tests omit --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out DIR`. Compile `probe.go.in` as a Go program and `probe.rs.in` as a Cargo example for each output, using separate Cargo targets. Follow the invocation and input argument in the drivers, pin to one CPU with `taskset`, and alternate Go/old/new with new/old/Go; keep correctness and timing distinct.
