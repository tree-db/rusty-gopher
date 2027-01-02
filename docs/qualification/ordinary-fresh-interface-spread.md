# Ordinary fresh scanned interface-slice spread

The ordinary checked-source route admits a direct return of a fresh empty
interface-slice literal spread with its exact lexical slice formal, after
confirming the actual physical three-operation sequence and scanned layout.
The existing qualified heap capacity transaction governs growth, including the
nonempty case. Neither an existing destination nor a caller-supplied append
profile is admitted by this proof.

Historical evidence: compiler base 86995bb39123f54e27df272a6c3675c092694b61,
candidate tree b36517fc67e942c9d986d20e7d4c62bafa76fa1b. Source-only focus
passed 11 cases (six ordinary positives, four strict refusals and the root).
The current live guard for the measured source and linked runs was
4b9f0f080c68bab5552a762681f1168d61e51537; this is not a claim about hosted
qualification on that revision.

- Go 1.26.3 original `src/cmd/go/testdata/script/build_issue62156.txt`:
  extracted the exact three ordinary module files, without executing the
  upstream script or modifying the program. Native Go returned zero with
  empty output. Both ordinary CLI layouts emitted 21 files, including 15
  Rust sources; each linked debug/release Rust execution matched native Go.
  The retained source archive contained 50 files and 12 directories, and
  each actual binary dependency roster contained the complete 15 Rust files
  for its layout, including both original source counterparts.
- Independent, ordinary nonempty and empty spread witness:
  native Go returned zero, empty stdout and the exact stderr
  `7 11 3 3 false false 0 0 0 0 1 1 9 9\n` (37 bytes). Independent backing,
  nonnil empty results, lengths and capacities were observed. Both ordinary
  CLI layouts emitted 19 files including 13 Rust sources; all four linked
  Rust runs matched the frozen native observation. The retained source
  archive contained 45 files and nine directories, and each dependency
  roster contained all 13 Rust files for its layout.

The permanent source-first parity wrapper preserves the complete exact module
and Go input files, confirms ordinary source counterpart ownership and scanned
spread emission, and uses the existing pinned native and Go-free linked Rust
parity harness. The wrapper is newly assembled coverage; its own fresh hosted
execution remains pending. No broader spread, forced profile, or application-
specific shortcut is implied.
