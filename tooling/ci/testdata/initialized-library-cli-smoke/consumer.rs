use go2rust_output::GoLibrarySession;

fn main() {
    let mut session = GoLibrarySession::initialize().expect("initialized session");
    assert_eq!(session.call_Value(), 23);
    assert!(GoLibrarySession::initialize().is_none());
    println!("initialized {}", session.call_Value());
}
