use go2rust_output::{GoLibrarySession,GoLibraryHandle,GoLibraryErrorClass};
fn show(label:&str,v:Option<Vec<u8>>){
 let nil=v.is_none();let hex=v.unwrap_or_default().iter().map(|b|format!("{b:02x}")).collect::<String>();
 eprintln!("{label} {nil} {hex}");
}
fn report(mode:i64,h:&Option<GoLibraryHandle<'_>>,e:Option<GoLibraryErrorClass>){
 let cls=e.map(|e|{assert_eq!(e.package,"example.org/resourcefactorybytes/lib");e.variable}).unwrap_or("nil");
 eprintln!("open {mode} {} {cls}",h.is_none());
}
fn main(){
 let mut s=GoLibrarySession::initialize().unwrap();
 let(h,e)=s.open_copy_in_error_Open(None,0,Some(&[]));report(0,&h,e);assert!(h.is_none());drop(h);
 let mut caller=vec![0,255];
 let(h,e)=s.open_copy_in_error_Open(Some(&caller),1,Some(&caller));report(1,&h,e);let mut r=h.unwrap();
 show("caller",Some(caller.clone()));
 let held_key=r.snapshot_Key();let held_value=r.snapshot_Value();
 show("key",held_key.clone());show("value",held_value.clone());
 caller[0]=77;show("caller changed",Some(caller.clone()));
 show("retained key",r.snapshot_Key());show("retained value",r.snapshot_Value());
 eprintln!("close {} {}",r.call_Close(),r.call_Close());drop(r);
 let(h,e)=s.open_copy_in_error_Open(None,2,Some(&[]));report(2,&h,e);let mut r=h.unwrap();
 show("nil key",r.snapshot_Key());show("empty value",r.snapshot_Value());drop(r);
 let(h,e)=s.open_copy_in_error_Open(Some(&[]),3,None);report(3,&h,e);let mut r=h.unwrap();
 show("empty key",r.snapshot_Key());show("nil value",r.snapshot_Value());drop(r);
 show("held key",held_key);show("held value",held_value);
 let(h,e)=s.open_copy_in_error_Open(Some(&[9]),4,Some(&[254]));report(4,&h,e);let mut r=h.unwrap();
 show("new key",r.snapshot_Key());show("new value",r.snapshot_Value());
 eprintln!("new close {}",r.call_Close());
}
