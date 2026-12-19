# Unchanged Go quoted-printable production replay

The pinned Go 1.26.3 production files reader.go and writer.go are unchanged.
Run ./verify-native-mime-production.sh with the qualified compiler and the
pinned Go and Rust toolchains. The verifier translates twice, checks generated
file equality and runs the independent external Rust consumer in debug and
release against the native Go standard library. All 153 records agree
byte-for-byte (SHA-256 8b9675929a8160e393761a3f83e52f470ced5d930044161f5ad5ed72ebdd85b0).
The independent harness covers 17 byte streams, three modes and three chunk
sizes. The generated production Rust and its support code are archived here.
No original native Rust test-suite pass is claimed: selected original tests
refuse at the os/exec import before creating a crate.
