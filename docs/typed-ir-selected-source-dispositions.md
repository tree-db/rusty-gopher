# Explicit selected-source dispositions (typed IR)

An ordinary checked Go package can contain Go declarations implemented by
selected assembly. A generated Rust counterpart for another function in that
package does not implement the assembly function. The default typed-IR
translator continues to refuse a selected foreign-bearing source package.

Use the explicit first ordinary profile only when the selected assembly has
an authenticated, unentered source role:

```sh
go2rust translate --backend typed-ir --source MODULE --package . \
  --tests omit --postprocess none --out NEW_DIRECTORY \
  --source-dispositions MODULE/source-dispositions.json
```

The manifest schema is `go2rust-selected-source-dispositions/v1`. Every
selected assembly-bearing local owner must be explicitly listed with
`disposition: "generated_unentered_assembly"`, the exact regular selected
assembly files (module-relative path, byte count, SHA-256), and the complete
selected original bodyless Go declarations. A bodyless row includes its stable
original function ID, exact physical Go file hash and declaration/noescape
directive byte ranges and hashes, and the local assembly TEXT symbol matched
to the original canonical checked Go declaration. The manifest alone does
not authorize a native call.

The first profile is the same fixed ordinary Go 1.26.3/linux/amd64 non-FIPS,
CGO-disabled cache-only source selection as the checked manual profiles.
No Cgo, embedded data, unclassified foreign inputs, unknown assembler startup
data or foreign symbol providers are admitted. The original complete Go
checker graph and all original package variables, Info.InitOrder and
explicit init roots are retained. The implementation may exclude a proved
bodyless declaration from initial generated body registration, but the
original checked declaration remains in the actual function graph. A
reachable direct call, retained function reference, initializer, dynamic
root or other actual crossing is refused before Rust publication.

Ordinary v1 local hand-written Rust body adapters can coexist. A hand-owned
body does not erase its original checked source from the no-entry proof.
Maintenance, tests, external/capsule adapters, source maps, heap profiles
and postprocessing are not combined in this first explicit profile.
The separate failure diagnostics option can record the actual source role
and normal failure; a source-only bodyless declaration is not an override
candidate or a substitute for a completed Rust build.

On successful full typed-IR generation the new crate includes
`go2rust-source-dispositions.json`, containing the exact checked source
custody and completed no-entry/whole-initializer proof. This receipt claims
neither generated foreign implementation nor a provider grant. The output
is a fresh physically disjoint directory; original source is not modified.
This is a bounded source role, not a general assembler translator or a
license to omit package initialization effects.
