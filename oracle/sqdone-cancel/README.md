# Go blog pipeline cancellation oracle

Unchanged [`sqdone2.go`](https://github.com/golang/website/blob/eaf4e1aa02a736d035f64e9a0449cace03bc407f/_content/blog/pipelines/sqdone2.go) from the Go team’s [Pipelines and cancellation](https://go.dev/blog/pipelines) example. Pinned original bytes, including the OMIT tag. See the [upstream BSD license](../entry-file/LICENSE-Go-Website).

This graph reads exactly one result before broadcasting shutdown. The generated OS-thread path can model that close by dropping the sole downstream receiver. There is no implicit join. A delayed worker and buffered/empty/ordinal controls qualify observable behavior; arbitrary `select` and `sqdone3` early worker exit are outside this proof.

[Open the recorded output, full generated Rust and provenance.](../../evidence/os-thread-cancellation/recorded/50572511576/)
