# Unmodified Time Formatting/Parsing under explicit UTC

All eight original rows pass in Go and in both Go-free Rust profiles. Each live run is checked against a distinct clock bracket and joined with its other rows; there is no prerecorded timestamp. Fixed cases verify the checked layout forms, year zero, leap date, offset normalization and exact parse error formatting. Other layouts, named zones outside scope and runtime parsing remain unsupported. Eight atomic controls include the missing UTC opt-in. Unchanged Epoch and Time both pass again with byte-identical generated crates. No default lesson count change.

See GBE-UTC-TIME-LAYOUTS.md and verify-gbe-utc-time-layouts.py at the repository root for the exact pinned original, replay instructions and scope. The complete generated Rust crates are included here.
