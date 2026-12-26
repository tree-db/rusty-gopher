use go2rust_output::GoLibrarySession;
use std::fmt::Write as _;
fn observe(label:&str,v:&Option<Vec<u8>>) {
    let mut text=String::new();
    if let Some(bytes)=v {for b in bytes {write!(&mut text,"{b:02x}").unwrap();}}
    eprintln!("{label} nil={} len={} bytes={text}",v.is_none(),v.as_ref().map_or(0,Vec::len));
}
fn main() {
    let mut s=GoLibrarySession::initialize().expect("initialized session");
    eprintln!("nil-open {}",s.open_Open(0,false).is_none());
    {
        let mut h=s.open_Open(7,true).expect("reader");
        eprintln!("first-epoch {}",h.call_Epoch());
        let held=h.snapshot_Read();observe("held-before",&held);
        eprintln!("set {}",h.call_Set(42));
        observe("new-after",&h.snapshot_Read());
        observe("held-after",&held);
        eprintln!("close {} {}",h.call_Close(),h.call_Close());
        observe("post-close",&h.snapshot_Read());
        eprintln!("set-closed {}",h.call_Set(8));
    }
    {
        let mut h=s.open_Open(8,true).expect("reader");
        eprintln!("second-epoch {}",h.call_Epoch());
        observe("second",&h.snapshot_Read());
    }
    {
        let mut h=s.open_Open(9,true).expect("reader");
        eprintln!("third-epoch {}",h.call_Epoch());
        observe("third",&h.snapshot_Read());
        eprintln!("third-close {}",h.call_Close());
    }
}
