The two function declarations in `official/ordered.go` are copied byte-for-byte
from Go 1.26.3 [`src/sort/sort.go`](https://github.com/golang/go/blob/go1.26.3/src/sort/sort.go#L170-L181),
SHA-256 `100e49103d23dd6b8335a50b17ae6e9db2b056cb1217d964dcf58852c3c6f8a1`.
The small package/import header is replay glue. The compiler translates both
declarations without changing either body. It does not translate the entire
upstream `sort` package. The original Go toolchain's `slices.ExampleSort` runs in
Go as a separate control; the cases under `cmd/replay` are added parity tests.
