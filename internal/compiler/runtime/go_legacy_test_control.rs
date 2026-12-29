use std::fs::{File, OpenOptions};
use std::io::Write;
use std::sync::{Mutex, OnceLock};

static SHORT: OnceLock<bool> = OnceLock::new();

pub(crate) fn short() -> bool {
    *SHORT.get_or_init(|| match std::env::var_os("RG_TEST_SHORT").as_deref() {
        None => false,
        Some(value) if value == "0" => false,
        Some(value) if value == "1" => true,
        _ => panic!("RG_TEST_SHORT must be unset, 0, or 1"),
    })
}

static RECEIPT: OnceLock<Option<Mutex<File>>> = OnceLock::new();

fn hex(bytes: &[u8]) -> String {
    use std::fmt::Write as _;
    let mut out = String::with_capacity(bytes.len() * 2);
    for byte in bytes {
        write!(out, "{byte:02x}").unwrap();
    }
    out
}

pub(crate) fn finish(package: &str, source: &str, name: &str, failed: bool, reason: Option<&[u8]>) {
    let status = match (failed, reason) {
        (true, _) => "FAIL",
        (false, Some(_)) => "SKIP",
        (false, None) => "PASS",
    };
    if let Some(reason) = reason {
        let mut stderr = std::io::stderr().lock();
        let _ = stderr.write_all(reason);
        let _ = stderr.write_all(b"\n");
        if !failed {
            let _ = writeln!(stderr, "--- SKIP: {name}");
        }
    }
    // Libtest reports this Rust wrapper. The separate receipt reports the
    // outcome of its checked original Go root, including dynamic skips.
    let receipt = RECEIPT.get_or_init(|| {
        std::env::var_os("GO2RUST_LEGACY_TEST_RECEIPT").map(|path| {
            Mutex::new(
                OpenOptions::new()
                    .write(true)
                    .create_new(true)
                    .open(path)
                    .expect("new legacy Go test receipt"),
            )
        })
    });
    if let Some(receipt) = receipt {
        let reason = reason.map(hex);
        writeln!(
            receipt.lock().unwrap(),
            "go2rust-legacy-test/v1\t{}\t{}\t{}\t{}\t{}",
            hex(package.as_bytes()),
            hex(source.as_bytes()),
            hex(name.as_bytes()),
            status,
            reason.as_deref().unwrap_or("-")
        )
        .expect("write legacy Go test receipt");
    }
}
