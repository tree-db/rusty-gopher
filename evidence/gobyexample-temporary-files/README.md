# Unchanged Temporary Files and Directories native replay

Go 1.26.3 and Go-free Rust 1.93.1 debug/release ran the unchanged lesson in fresh disposable caller-owned directories. Actual random names and private root paths are normalized only after checking their shape, emitted paths, and final filesystem state. The tests include a last-wildcard holdout, real partial-write errors and cleanup ordering, non-root restrictive umasks, synthetic sentinel preservation, and six atomic refusals. No preexisting filesystem entries are authorized for deletion.

The compiler reads and writes only entries it owns in this profile. It matches the tested Go behavior of retaining a child when the created directory cannot be read at cleanup. Reading and Writing Files also passed on the same compiler. Native target: Linux GNU x86-64 LP64 and procfs, with documented caller isolation.

Compiler source 6c54027455dae2c3d113b98c35a05b31babd3ac2 (tree 4388dbd5001798c6008abc1ee7b0bae79d208f1b), exact compile digest in the receipt.

Replay: `python3 -I verify-gbe-temporary-files.py COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE`.
