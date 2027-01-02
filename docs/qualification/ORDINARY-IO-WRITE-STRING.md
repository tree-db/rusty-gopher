# Ordinary local io.WriteString

The ordinary typed-IR backend admits the canonical selected Go 1.26.3 io.WriteString operation for the proven local generated Writer population within the existing io startup scope. It selects the dynamic StringWriter method when the actual boxed concrete type implements it, and otherwise calls the generated Writer with a newly materialized byte slice. Method results remain the actual returned count and error. This is a local generated-method boundary, not an external file, network, or arbitrary I/O adapter.

Two conforming local in-memory programs were independently measured against native Go in both ordinary default and readable layouts with debug and release Rust profiles. Native and generated Rust status and stream bytes matched in all eight executions, using no Go runtime in the linked Rust programs:

| Witness | Native status | stdout bytes | stderr bytes | Linked equivalence |
| --- | ---: | ---: | ---: | ---: |
| Dynamic StringWriter vs Writer dispatch, two generated pointers | 0 | 0 | 22 | 4/4 |
| UTF-8 payload, StringWriter retains its string, fallback Writer copies to owned bytes and mutates only that copy | 0 | 0 | 48 | 4/4 |

In the second case, the original string and retained string remain unchanged, while the Writer's own copied slice begins with X. This does not assert that a Writer may mutate or retain its input argument, or that incoming slice aliasing is observable on a conforming call. Both actual native oracles were measured once; each actual source pair was archived and linked without regenerating source or repeating the native oracle. The archived pairs each contained 51 regular files, 12 directories, and 13 generated Rust paths per layout. Every linked mode used the complete physical Rust dependency roster and platform-only ELF dependencies.

Historical measured compiler base: 1f2ef3a55f950ab6277af19be6a114c504e452c3. Candidate tree: 465bde792e9dad9567ea9cda6c85f296c441aa91. The first source pair was generated on that exact base; retained builds were guarded with live d6b83c8fc73510ce0a391ab1006da17a691c9b76. The second source pair was built privately on that same authenticated historical candidate; live main was d6b83c8fc73510ce0a391ab1006da17a691c9b76 throughout the retained four builds. These are historical local comparisons, not a claim about a later or hosted current build.

The paired source-level test verifies both ordinary layouts, actual source/physical call and method-binding roster, and the existing io startup proof; copied control rows refuse missing or altered ownership rather than granting an arbitrary import operation. The durable linked regression runs both exact original programs through the generic archive-backed parity helper.
