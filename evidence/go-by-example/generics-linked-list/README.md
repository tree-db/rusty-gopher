# Go by Example: complete Generics command, qualified heap profile

The [unchanged upstream Generics lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/generics/generics.go) translates to a [complete standalone Rust crate](upstream/generated) with the explicit `go1.26.3-linux-amd64-v1-heap` profile. Its previously supported closed `SlicesIndex` and newly supported linked `List[int]` run together. The generated crate needs no Go binary or original Go source to build and run. This is an opt-in profile result, not a new default-profile pass.

The typed list rules admit one closed command-local two-pointer header and the exact recursive node plus `Push` and `AllElements` plans. A header copy shares its existing node identities and links without sharing the header variables themselves. Typed audit excludes header pointers, escapes and other element types. No general recursive generic structs or Rust public ABI is claimed.

- The pinned source SHA-256 is `d070bee32f553632b83695063238193edb07d29ba609d12fb478d461dc352563`. Go 1.26.3 Linux/amd64 v1 with `-gcflags=all=-d=variablemakethreshold=0` and Go-free Rust 1.93.1 debug/release agreed byte for byte, including stderr.
- The renamed `Chain[int]` variant checks true nil empty slices, independent returned backing, shallow copies and assignment, shared-tail overwrites, and detached tails not reconnecting. Its 1,025-item slice has capacity 1,280 in both native profiles and the pinned Go oracle.
- A separate 65,536-node variant checks overwriting and freeing a long shared branch, then dropping/resetting the last header and an ordinary scope exit. Both native Rust builds pass with a **512 KiB stack on the resulting executable**.
- Seven valid Go controls refuse before output, including the unchanged lesson under the default profile. Six structural refusals cover explicit header pointers, node escapes, unsupported element specialization, method values, closure captures and a changed link-mutation body.
- Neighbor checks replayed Sorting, closed slice indexing (whose complete checked-in generated crate is byte-identical), and Base64 under their prior scoped profiles. These are regression checks, not additional new passes.

Replay with a compiler built from this tree and the pinned upstream source snapshot:

    python3 verify-generic-linked-int-list.py /path/to/go2rust /path/to/gobyexample /new/evidence/dir

`SHA256SUMS` covers the sources, outputs, refusal reports and generated Rust. The exact compiler build used source commit `0f766e7dea2b7a636369891a72fcea6a76a8d316` (tree `494fb344d9fb6bf690a24005f387c992c9959feb`). The executed replay commit `8a4c9704700aa9f4ed2fcb1e8bf4cde9322841f3` changed the fixture only, adding a selected `SlicesIndex` instance to the renamed controls rather than altering the original program or compiler. Compiler binary SHA-256: `fb498203252d46decca2e451c5cede8e39e2b66143930688b34055d7a62b3acf`.

## Attribution

“Go by Example: Generics” is part of Go by Example by Mark McGranaghan and Eli Bendersky. The [pinned notice](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/README.md#license) attributes copyright to Mark McGranaghan and makes the work available under [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/). The original Go text is unmodified; variants rename the two list types and change the command body or the indicated negative-control operation. Rust files are generated adaptations.
