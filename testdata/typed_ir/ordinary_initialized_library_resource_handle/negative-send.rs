use go2rust_output::GoLibrarySession;
fn main() {
    let mut s=GoLibrarySession::initialize().unwrap();
    let mut h=s.open_Open(1,true).unwrap();
    std::thread::scope(|scope| {
        scope.spawn(move || h.call_Epoch());
    });
}
