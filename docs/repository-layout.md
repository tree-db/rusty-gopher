# Repository layout

The repository contains the Go-to-Rust compiler **and** the original programs, oracle runs, and generated Rust used to verify it. The latter are test inputs and evidence, not extra packages to build as part of the compiler.

| Area | What belongs here |
| --- | --- |
| Go module at the root | Build/install the CLI with the same documented commands. Keep package boundaries about shared implementation, not just file counts. |
| [scripts/verify](../scripts/verify) | Replay commands and support scripts. Put new verifiers here, not in the repository root. |
| [tooling](../tooling) | Shared developer tooling and CI drivers. |
| [audits](../audits) and [benchmarks](../benchmarks) | Cohort-wide correctness audits and paired benchmarks. |
| [upstream](../upstream), [fixtures](../fixtures), [oracle](../oracle) | Pinned sources, smaller compiler fixtures, and behavioral references. |
| [generated](../generated) and [evidence](../evidence) | Generated Rust outputs and recorded validation evidence. Do not quietly rewrite historical results when moving tooling. |
| [Qualification notes](qualification) and [design notes](design) | Per-feature behavior, limits, and replay instructions. |

## Run a verifier

From the repository root:

```sh
./verify --list
./verify --path readable-private-bridge
go build -o /tmp/go2rust .
./verify readable-private-bridge /tmp/go2rust
```

The dispatcher accepts an exact filename or an unambiguous short name. It forwards arguments without changing the working directory; an output path remains relative to the caller exactly as before. You can use the full path to the dispatcher from outside the checkout. The scripts use fixed paths relative to their own location, so they can also run from a source archive without a Git checkout where the original verifier permits it.

Older replay notes that say `bash verify-NAME.sh ARGS` refer to the same program now at `./verify verify-NAME.sh ARGS` or `bash scripts/verify/verify-NAME.sh ARGS`. Only the [previously advertised root shortcuts](../scripts/verify/compatibility.txt) stay in the root; use the dispatcher for new scripts. For shell-only support code, use `./verify --path replay-output.sh` to obtain the file to source.

Historical receipts can identify a small number of root Markdown files by both filename and digest. These files stay in place. For new qualification work, put evidence alongside the relevant corpus and link a note under `docs/qualification`.
