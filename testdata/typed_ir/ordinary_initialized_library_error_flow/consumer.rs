use go2rust_output::{GoLibrarySession,GoLibraryErrorClass};
use std::fmt::Write as _;
fn observe(label:&str,v:&Option<Vec<u8>>,err:Option<GoLibraryErrorClass>) {
    let mut text=String::new();
    if let Some(bytes)=v {for b in bytes {write!(&mut text,"{b:02x}").unwrap();}}
    let class=err.map_or_else(||"-".to_owned(),|x|format!("{}.{}",x.package,x.variable));
    eprintln!("{label} nil={} len={} bytes={text} error={class}",v.is_none(),v.as_ref().map_or(0,Vec::len));
}
fn main() {
    let mut s=GoLibrarySession::initialize().expect("initialized session");
    let (v,e)=s.copy_in_byte_error_Get(None,0);observe("nil-missing",&v,e);
    let (v,e)=s.copy_in_byte_error_Get(Some(&[]),0);observe("empty-ok",&v,e);
    let mut source=vec![0,255,3];
    let (held,held_err)=s.copy_in_byte_error_Get(Some(&source),0);observe("partial-other",&held,held_err);
    let (v,e)=s.copy_in_byte_error_Get(Some(&source),1);observe("override-missing",&v,e);
    let (v,e)=s.copy_in_byte_error_Get(Some(&source),2);observe("clear-error",&v,e);
    let (v,e)=s.copy_in_byte_error_Get(None,2);observe("nil-ok",&v,e);
    let (v,e)=s.copy_in_byte_error_Relay(Some(&source));observe("relay-other",&v,e);
    let (v,e)=s.byte_error_Local(false);observe("local-zero",&v,e);
    let (v,e)=s.byte_error_Local(true);observe("local-branch",&v,e);
    source[0]=8;
    let (v,e)=s.copy_in_byte_error_Get(Some(&source),0);observe("reused-ok",&v,e);
    observe("old-partial",&held,held_err);
}
