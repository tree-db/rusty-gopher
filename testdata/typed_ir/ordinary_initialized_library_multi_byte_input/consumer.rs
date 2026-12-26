use go2rust_output::GoLibrarySession;
use std::fmt::Write as _;
fn put(s:&mut GoLibrarySession,label:&str,key:Option<&[u8]>,marker:u8,value:Option<&[u8]>) {
    let (kn,vn,kl,vl)=s.copy_in_Put(key,marker,value);
    eprintln!("{label} {kn} {vn} {kl} {vl}");
}
fn observe(label:&str,v:&Option<Vec<u8>>) {
    let mut text=String::new();
    if let Some(bytes)=v {for b in bytes {write!(&mut text,"{b:02x}").unwrap();}}
    eprintln!("{label} nil={} len={} bytes={text}",v.is_none(),v.as_ref().map_or(0,Vec::len));
}
fn main() {
    let mut s=GoLibrarySession::initialize().expect("initialized session");
    put(&mut s,"nil-empty",None,9,Some(&[]));
    observe("nil-key",&s.snapshot_Key());
    observe("empty-value",&s.snapshot_Value());
    put(&mut s,"empty-nil",Some(&[]),10,None);
    observe("empty-key",&s.snapshot_Key());
    observe("nil-value",&s.snapshot_Value());
    let mut key=vec![0,255,9];
    put(&mut s,"same-slice",Some(&key),41,Some(&key));
    let held=s.snapshot_Key();
    observe("held-key",&held);
    observe("separate-value",&s.snapshot_Value());
    observe("caller-source",&Some(key.clone()));
    key[1]=7;
    put(&mut s,"reuse",Some(&key),17,Some(&[0,1]));
    observe("retained-key",&s.snapshot_Key());
    observe("retained-value",&s.snapshot_Value());
    observe("old-snapshot",&held);
    eprintln!("match {} {} {} {}",s.copy_in_Match(9,Some(&key),Some(&key)),s.copy_in_Match(8,Some(&key),Some(&key)),s.copy_in_Match(9,None,Some(&[])),s.copy_in_Match(9,Some(&[]),Some(&[])));
    eprintln!("inspect {} {}",s.copy_in_Inspect(None),s.copy_in_Inspect(Some(&[])));
}
