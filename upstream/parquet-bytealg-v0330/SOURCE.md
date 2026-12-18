# Original parquet-go v0.33.0 internal/bytealg

This is the full unchanged [internal/bytealg directory](https://github.com/parquet-go/parquet-go/tree/d5d05d39f791065cf4bac81da91dec4408b6c3b4/internal/bytealg) from v0.33.0, plus its original Go
test helper internal/quick, module metadata, and license. Each original
file is pinned by Git blob and SHA-256. The rest of the module is not part
of this scope.

The production comparison is specifically Go 1.26.3 linux/amd64 v1,
GOFLAGS=-tags=purego, with the default compiler experiments. The three
selected files are broadcast_purego.go, bytealg.go, and count_purego.go.
The assembly, SIMD, default build, and remainder of Parquet are not
translated or verified here.
