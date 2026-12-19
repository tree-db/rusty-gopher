# Native Tickers replay

Verified unchanged upstream against Go 1.26.3 and native Rust 1.93.1 debug and release. See receipt.json for live clock and formatting comparisons, actual Stop and acknowledged done handoff, the slow-consumer skip control, pre-deadline Stop control, five deliberate mutants, and unsupported cases. Successful comparisons also require empty stderr; those empty captures are omitted here. Private scratch prefixes only are removed from mutant diagnostics. The combined compiler also passed the unchanged Switch real timezone replay and Signals real SIGINT and SIGTERM replays.
