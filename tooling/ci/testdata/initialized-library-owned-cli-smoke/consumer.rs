use go2rust_output::GoLibrarySession;
fn main() {
    let mut session=GoLibrarySession::initialize().expect("initialized");
    assert_eq!(session.copy_in_snapshot_Remember(None,None),None);
    assert_eq!(session.copy_in_snapshot_Remember(None,Some(&[])),Some(vec![]));
    let mut caller=vec![0,7];
    let held=session.copy_in_snapshot_Remember(Some(&caller),Some(&caller));
    assert_eq!(held,Some(vec![1,7]));
    assert_eq!(caller,vec![0,7]);
    assert_eq!(session.snapshot_Current(),held);
    let (value,error)=session.byte_error_Pair(false);
    assert_eq!(value,held);
    let error=error.expect("initialized singleton");
    assert_eq!(error.package,"example.invalid/initialized-library-owned-cli-smoke");
    assert_eq!(error.variable,"Missing");
    let (value,error)=session.byte_error_Pair(true);
    assert_eq!(value,held);
    assert_eq!(error,None);
    caller[1]=9;
    assert_eq!(session.snapshot_CurrentKey(),Some(vec![5,7]));
    assert_eq!(session.snapshot_Current(),Some(vec![1,7]));
    assert_eq!(held,Some(vec![1,7]));
    assert_eq!(session.copy_in_snapshot_Remember(None,Some(&caller)),Some(vec![1,9]));
    assert_eq!(held,Some(vec![1,7]));
    println!("owned byte/error smoke");
}
