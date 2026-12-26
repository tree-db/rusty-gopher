use go2rust_output::GoLibrarySession;

fn hex(bytes: &[u8]) -> String {
    bytes.iter().map(|b| format!("{b:02x}")).collect()
}
fn main() {
    let mut session = GoLibrarySession::initialize().unwrap();
    let (absent, e) = session.open_raw_string_error_NewToken(&[], false);
    let unavailable = e.map(|e| {
        assert_eq!(e.package, "example.invalid/initialized-library-raw-string-smoke");
        e.variable == "Unavailable"
    }).unwrap_or(false);
    println!("absent {} {unavailable}", absent.is_none());
    drop(absent);
    let mut caller = vec![0x81,0,0xf5,0x6d];
    let (token,e) = session.open_raw_string_error_NewToken(&caller, true);
    assert!(e.is_none());
    let mut token = token.unwrap();
    let held = token.snapshot_Contents().unwrap();
    caller[0] = 0x22;
    println!("raw {} retained {} caller {}", hex(&held),
             hex(&token.snapshot_Contents().unwrap()), hex(&caller));
    let closed = token.call_Close();
    let is_nil = token.snapshot_Contents().is_none();
    drop(token);
    let (empty,e) = session.open_raw_string_error_NewToken(&[], true);
    assert!(e.is_none());
    let mut empty = empty.unwrap();
    let contents = empty.snapshot_Contents();
    println!("empty {} {}", contents.is_none(), contents.as_ref().unwrap().len());
    println!("close {closed} {is_nil} held {}", hex(&held));
}
