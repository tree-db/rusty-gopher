# Authenticated external Go source: ordered map keys

`--external-source-pin FILE` is an opt-in, offline source profile. It accepts one versioned Go module package
for an explicitly selected legacy-layout command with `--tests omit`. It does not support a general external
module loader, third-party initialization, external test selection, or wider generic calls. Without the flag,
external dependencies follow ordinary importer behavior.

The versioned JSON pin names `package`, `module`, `version`, `sum` (the `h1:` Go module checksum),
`app_go_mod_sha256`, `app_go_sum_sha256`, and `go_files_sha256` (direct production Go basenames to SHA-256).
Use the unchanged command/module metadata and a preseeded Go module cache with the corresponding archive and
extracted package. The profile checks the exact ordinary Go file inventory before and after Go metadata
collection; build variants, direct non-Go files, package variables/init/directives and non-proved import
or indirect call paths are refused. It type-checks the full selected package from authenticated archive bytes,
then emits only the typed direct-call declaration closure; unavailable declarations are listed separately.
The caller supplies a trusted Go 1.26.3 SDK targeting Linux/amd64/v1 with cgo off. The module pin does not authenticate
the Go SDK. The generated crate receipts record both the original mapped leaf and the selected declaration set.

This replay pins `zgo.at/zstd@v0.0.0-20260819203842-7567984d0ee9` at
[upstream commit 7567984d0ee9](https://github.com/arp242/zstd/tree/7567984d0ee94130e960e422ac1995b871d0aafb).
It calls the original `zmap.KeysOrdered` and its original `Keys` leaf using an **authored command** with
`map[string]string`. The verifier checks exact Go/Rust status, stdout and stderr, including raw byte order,
a single map operand evaluation, backing independence, and nonnil empty slices with their length/capacity.
Debug and release Rust must compile the actual mapped dependency leaf, with Go absent from the Rust build/run
environment. Old flag-off calls and diagnostics are compared separately, and wrong pins or a function-value
use must refuse without a crate. The verifier also seals a copy of the upstream MIT notice with the report.
No upstream Go files or generated donor code are vendored here. Retain the upstream notice when distributing
derived material; see the [exact upstream license](https://github.com/arp242/zstd/blob/7567984d0ee94130e960e422ac1995b871d0aafb/LICENSE).

With Go 1.26.3 and actual Rust/Cargo 1.93.1 on the Linux/amd64 path, prepare the Go cache independently (Go
archive, .mod/.info/.ziphash for that version). The verifier clones only those cache records into its report
scratch, unpacks offline, checks the archive/extracted source and notice, and never fetches dependencies:

```sh
python3 -IB scripts/verify/verify-external-zmap-keys-ordered.py \
  /path/to/current-main-go2rust /path/to/candidate-go2rust /new/report \
  --modcache /path/to/seeded/go-module-cache
```

The two executables must correspond to the exact source revisions being compared. The checker is manual by
design, not a new required/default networked CI step. This is not a result for Uni, the unchanged
`TestKeysOrdered` suite, or other zmap operations.
