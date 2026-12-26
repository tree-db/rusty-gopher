use go2rust_output::GoLibrarySession;

fn main() {
    let mut session=GoLibrarySession::initialize().expect("initial library session");
    assert!(GoLibrarySession::initialize().is_none());
    let (value,ok)=session.call_Snapshot();
    eprintln!("before {value} {ok}");
    eprintln!("bump {}",session.call_Bump(5));
    let (value,ok)=session.call_Snapshot();
    eprintln!("after {value} {ok}");
    let a=session.call_Compare(255,0);
    let b=session.call_Compare(0,255);
    eprintln!("cmp {a} {b}");
    drop(session);
    assert!(GoLibrarySession::initialize().is_none());
}
