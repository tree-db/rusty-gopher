# Native io.SectionReader.Size qualification

Run with the pinned Go 1.26.3 Linux amd64 v1 and Rust 1.93.1 toolchains:

    python3 -I scripts/verify/section-reader/verify.py /tmp/rusty-gopher /tmp/rg-section-size-new

This tests the complete untouched stock io/example_test.go with three
selected output examples. Read and ReadAt are existing positive controls;
Size is new. Selecting the neighboring Read examples keeps their real
log.Fatal calls and uses the existing stdout-Example import proof. A Size-only
selection is not claimed to admit the original file's otherwise unused log.

A separate normal in-memory command checks that the declared section size
does not move with the current read cursor, that ReadAt leaves that cursor
unchanged, and that nested, zero-length, and shorter-backed sections report
their own declared sizes. It uses neither an input failure nor any external
stream. Both generated Rust profiles build offline and execute without Go.

