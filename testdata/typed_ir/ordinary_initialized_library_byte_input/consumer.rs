use go2rust_output::GoLibrarySession;
use std::fmt::Write as _;

fn observe(label: &str,value: &Option<Vec<u8>>) {
    let mut text=String::new();
    if let Some(bytes)=value {
        for b in bytes { write!(&mut text,"{b:02x}").unwrap(); }
    }
    eprintln!("{label} nil={} len={} bytes={text}",value.is_none(),value.as_ref().map_or(0,Vec::len));
}
fn main(){
    let mut session=GoLibrarySession::initialize().expect("initialized session");
    let (n,l)=session.copy_in_Inspect(None);
    eprintln!("inspect-nil {n} {l}");
    let (n,l)=session.copy_in_Inspect(Some(&[]));
    eprintln!("inspect-empty {n} {l}");
    observe("keep-nil",&session.copy_in_snapshot_Keep(0,None));
    observe("keep-empty",&session.copy_in_snapshot_Keep(0,Some(&[])));
    observe("retained-empty",&session.snapshot_Current());
    let mut source=vec![0u8,255,7];
    observe("source-before",&Some(source.clone()));
    let held=session.copy_in_snapshot_Keep(42,Some(&source));
    observe("held",&held);
    observe("source-after",&Some(source.clone()));
    source[1]=16;
    observe("retained-before-change",&session.snapshot_Current());
    assert!(session.call_MutateRetained(99));
    observe("retained-after-change",&session.snapshot_Current());
    observe("held-after-change",&held);
    observe("reuse",&session.copy_in_snapshot_Keep(17,Some(&source)));
    observe("source-reused",&Some(source.clone()));
}
