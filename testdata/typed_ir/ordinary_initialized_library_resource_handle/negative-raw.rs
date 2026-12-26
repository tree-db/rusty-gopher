use go2rust_output::GoLibrarySession;
fn main() {
    let mut s=GoLibrarySession::initialize().unwrap();
    let h=s.open_Open(1,true).unwrap();
    let _raw=h.receiver;
}
