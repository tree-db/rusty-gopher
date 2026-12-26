use go2rust_output::GoLibrarySession;
use std::fmt::Write as _;

fn observe(label: &str, value: &Option<Vec<u8>>) {
    let mut text=String::new();
    if let Some(bytes)=value {
        for b in bytes { write!(&mut text,"{b:02x}").unwrap(); }
    }
    eprintln!("{label} nil={} len={} bytes={text}",value.is_none(),value.as_ref().map_or(0,Vec::len));
}
fn main(){
    let mut session=GoLibrarySession::initialize().expect("initialized session");
    for (code,label) in ["nil","empty-literal","view","empty-view","fresh","full"].iter().enumerate(){
        observe(label,&session.snapshot_Bytes(code as u8));
    }
    let mut held=session.snapshot_Bytes(2);
    assert!(session.call_Mutate(1,42));
    observe("held",&held);
    observe("after-source",&session.snapshot_Bytes(2));
    held.as_mut().unwrap()[0]=11;
    observe("local-copy",&held);
    observe("after-local",&session.snapshot_Bytes(2));
}
