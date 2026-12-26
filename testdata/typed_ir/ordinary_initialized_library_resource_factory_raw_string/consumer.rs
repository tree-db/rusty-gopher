use go2rust_output::{GoLibrarySession,GoLibraryHandle,GoLibraryErrorClass};
fn show(label:&str,v:Option<Vec<u8>>){
 let nil=v.is_none();let hex=v.unwrap_or_default().iter().map(|b|format!("{b:02x}")).collect::<String>();
 eprintln!("{label} {nil} {hex}");
}
fn report(mode:i64,h:&Option<GoLibraryHandle<'_>>,e:Option<GoLibraryErrorClass>){
 let cls=e.map(|e|{assert_eq!(e.package,"example.org/resourcefactoryrawstring/lib");e.variable}).unwrap_or("nil");
 eprintln!("open {mode} {} {cls}",h.is_none());
}
fn main(){
 let mut s=GoLibrarySession::initialize().unwrap();
 let(h,e)=s.open_raw_string_error_Open(&[],0,&[]);report(0,&h,e);assert!(h.is_none());drop(h);
 let mut caller=vec![255,0,128];
 let(h,e)=s.open_raw_string_error_Open(&caller,1,&caller);report(1,&h,e);let mut r=h.unwrap();
 show("caller",Some(caller.clone()));
 let held_key=r.snapshot_RawKey();let held_tag=r.snapshot_RawTag();
 show("key",held_key.clone());show("tag",held_tag.clone());
 eprintln!("length {} {}",r.call_KeyLength(),r.call_TagLength());eprintln!("first {}",r.call_First());
 caller[0]=77;show("caller changed",Some(caller.clone()));
 show("retained key",r.snapshot_RawKey());show("retained tag",r.snapshot_RawTag());
 eprintln!("close {} {}",r.call_Close(),r.call_Close());show("closed key",r.snapshot_RawKey());drop(r);
 let(h,e)=s.open_raw_string_error_Open(&[],2,&[0,254]);report(2,&h,e);let mut r=h.unwrap();
 show("empty key",r.snapshot_RawKey());show("new tag",r.snapshot_RawTag());
 eprintln!("length {} {}",r.call_KeyLength(),r.call_TagLength());eprintln!("empty first {}",r.call_First());
 show("held key",held_key);show("held tag",held_tag);
 eprintln!("new close {}",r.call_Close());
}
