# Unchanged Go Tour channels program

[Source at the pinned upstream revision](https://github.com/golang/tour/blob/32dc98293039864d9aa3abaee017588d00a77a05/content/prog/tour/channels.go), Git blob `a3e18fca7ef8146e8e145322f4df8560a78b9683`, SHA-256 `aaf40be2a2e92cf549e93fb95c9f056b9f0d6bb1a6d91c14176dcc0b4ddb7dab`. See the [upstream BSD license](../go-tour-workers/LICENSE).

The program launches two workers and receives their sums on one channel. Both `17 -5 12` and `-5 17 12` are valid. The verifier also exercises a three-worker buffered fan-in with overlapping immutable slices and i64 wraparound. This is not a general channel scheduler or proof of cancellation, close, or arbitrary writes.
