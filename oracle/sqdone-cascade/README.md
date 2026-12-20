# Go blog two-stage pipeline cancellation oracle

Original unmodified [`sqdone3.go`](https://github.com/golang/website/blob/eaf4e1aa02a736d035f64e9a0449cace03bc407f/_content/blog/pipelines/sqdone3.go), including its OMIT tag. [Upstream BSD license](../entry-file/LICENSE-Go-Website).

The tested graph takes one result before cancelling. Retiring the sole final receiver cascades through private unbuffered edges to stop detached workers at both levels. Unlike sqdone2, this graph does not keep draining. Internal Go select choices after the sole observation are not reproduced or counted as general select support.

[Full generated Rust, original inputs and exact hosted replay](../../evidence/os-thread-two-stage-cancellation/recorded/50573331377/).
