# Go by Example: Methods (issue #193)

original/methods.go is unchanged from [Go by Example, Methods](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/methods/methods.go), blob e56cb6fca32e57f898e8a349bfc5d3278ab28163. Copyright Mark McGranaghan, [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/), as noted in the [pinned upstream README](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/README.md#license). The module file and controls are local replay scaffolding, not upstream examples.

The original refusals reach line 36, where rp.perim() invokes a value method through a *rect. Runtime support for the earlier direct pointer calls already exists. The adapter loads and clones the pointed named record once through the existing pointer representation, then calls the existing by-value method. Methods with pointer receivers continue seeing their original shared target. The copy path is limited to already supported plain named value records (no reference-bearing fields), direct typed nonvariadic selections and checked production bodies. The activated typed graph also keeps grouped builtins, unmodeled byte capacity, and transitive competing operands fail-closed; no promoted method, interface dispatch, bound method value, or wider receiver representation is added.

Qualification uses exact old and candidate compiler executables, Go 1.26.3, Rust 1.93.1 and a native linker. From the repository root:

    d=oracle/gobyexample-methods
    scratch=$(mktemp -d)
    bash "$d/verify.sh" OLD_COMPILER NEW_COMPILER "$d/original/methods.go" "$d/controls" "$scratch/results"

The script checks the old diagnostic, runs the unchanged Go lesson and independent controls, checks exact stdout and expected nil-receiver trap behavior against Go-free Rust in both debug/release and both default/heap profiles, and requires atomic refusal for unproved shapes. The checked-in generated/gobyexample-methods crate is the complete actual default output. Heap emits the same complete code and metadata plus the saved heap-append-profile.json sidecar. The receipts directory contains all raw stdout, normalized panic markers, and exact structured refusals from the qualifying runs.
