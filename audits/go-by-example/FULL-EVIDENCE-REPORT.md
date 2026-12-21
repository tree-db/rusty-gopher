# Full Go by Example evidence report

The report always lists all 85 pinned lessons. No source is removed because it
cannot yet run. The list of archived references is intentionally non-exhaustive;
no reference is not a failure, and a reference is not a current pass.

From the repository root:

    python3 -IB tooling/ci/tutorial_full_report.py \
      --references audits/go-by-example/executed-evidence.json

With an existing, extracted extended qualification artifact, use the compiler
commit, tree, and SHA-256 independently established for that run. Do not copy
identity out of an untrusted receipt merely to make it match.

    python3 -IB tooling/ci/tutorial_pure_batch_receipts.py \
      ARTIFACT_DIR PINNED_UPSTREAM_CHECKOUT --commit "$COMMIT" --tree "$TREE" \
      --compiler-sha256 "$COMPILER_SHA256" --emit-bundle > current.json
    python3 -IB tooling/ci/tutorial_full_report.py \
      --references audits/go-by-example/executed-evidence.json \
      --commit "$COMMIT" --tree "$TREE" --compiler-sha256 "$COMPILER_SHA256" \
      --current current.json

This calls the existing zero-exit byte-exact validator; it does not expand its
count. With no current bundle the count is null, not zero. An archived raw
bundle supplied via --archived-exact can add per-lesson evidence but never
enters that count. Source-pinned reference rows identify existing evidence;
this command does not fetch or reverify the linked bytes. Expected nonzero
exits, normalized/causal comparisons, opt-in and isolated services, and
original test roots are shown under separate scopes. If the optional Exit
receipt verifier is present, --expected-exit validates a separate current
receipt without affecting the zero-exit total.

The [durable historical receipt for 34 exact default-command matches](archived-exact/50670251895/README.md) preserves the verified original Actions evidence without depending on artifact retention. It is not a current-main result.
