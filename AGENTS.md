# Rusty Gopher contributor and agent workflow

Rusty Gopher is a deterministic, file-for-file Go-to-Rust translator. Coverage and correctness come first. Preserve the original Go files and tests, and keep generated Rust readable. Do not implement special cases keyed to a fixture name.

## Pick and own work

- Claim a GitHub issue or a named subtask before changing shared code. Record the unchanged upstream program or original test root, its pinned revision, and the first verified blocker. Keep all 85 Go by Example lessons in scope.
- One integration owner coordinates edits to shared compiler dispatch, package loading, code generation and required workflow files. Feature lanes own their own implementation and tests; agree on overlapping changes and compose them once. Do not push to another lane's branch.
- Distinguish translated, compiled, executed, and full original-suite parity. A coverage claim needs native Go and generated Go-free Rust evidence using the same inputs and intended profiles. A diagnostic or new fixture alone is not a new coverage pass.

## Qualify the decision

- Run a focused build and Go-versus-Rust validation before asking for full review. Reuse pinned toolchains and warm caches; isolate output and scratch paths by lane. Preserve logs for both successes and exact refusals.
- Qualify the exact prospective merge tree. Batch independent reviewed changes only when their base, scope and evidence are compatible; recheck the combined candidate with all required CI and review gates. Local or targeted checks are feedback, not substitutes for those gates.
- Separate a candidate's new defects from issues already present on current main. Follow [review triage](docs/review-triage.md). Never infer causal ownership solely from changed paths or bypass review resolution, required checks, or branch protection.
- New or expanded typed feature plans should declare which existing admission and semantic checks they need at planning time. Preserve diagnostic precedence and normal Go semantics. Test the relevant ordinary positive behavior and safe refusal boundaries.

See [continuous integration](docs/ci.md) for required qualification details. Report the evidence for what actually changed, not PR counts.
