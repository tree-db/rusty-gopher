use go2rust_output::{GoLibrarySession,GoLibraryErrorClass};
use std::fmt::Write as _;
fn observe(label:&str,v:&Option<Vec<u8>>,err:Option<GoLibraryErrorClass>) {
    let mut text=String::new();
    if let Some(bytes)=v {for b in bytes {write!(&mut text,"{b:02x}").unwrap();}}
    eprintln!("{label} nil={} len={} bytes={text} error_nil={}",v.is_none(),v.as_ref().map_or(0,Vec::len),err.is_none());
}
fn main() {
    let mut s=GoLibrarySession::initialize().expect("initialized session");
    let (v,e)=s.byte_error_Read(0);observe("nil",&v,e);
    let (v,e)=s.byte_error_Read(1);observe("empty",&v,e);
    let (held,held_error)=s.byte_error_Read(2);observe("held-before",&held,held_error);
    eprintln!("mutate-first {}",s.call_Mutate(255));
    let (v,e)=s.byte_error_Read(2);observe("new-after-first",&v,e);
    observe("held-after-first",&held,held_error);
    eprintln!("mutate-second {}",s.call_Mutate(0));
    let (v,e)=s.byte_error_Read(2);observe("new-after-second",&v,e);
    observe("held-after-second",&held,held_error);
}
