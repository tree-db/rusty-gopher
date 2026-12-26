use go2rust_output::{GoLibrarySession,GoLibraryErrorClass};
fn show(label:&str,v:Option<Vec<u8>>,err:Option<GoLibraryErrorClass>){
 let cls=err.map(|e|{assert_eq!(e.package,"example.org/resourcebytemethods/lib");e.variable}).unwrap_or("nil");
 let nil=v.is_none();
 let hex=v.unwrap_or_default().iter().map(|b|format!("{b:02x}")).collect::<String>();
 eprintln!("{label} {nil} {hex} {cls}");
}
fn main(){
 let mut s=GoLibrarySession::initialize().unwrap();
 eprintln!("nil {}",s.open_Open(false).is_none());
 let mut r=s.open_Open(true).unwrap();
 let mut x=vec![0,255];
 let held=r.copy_in_snapshot_Put(Some(&x),5,Some(&x));
 show("put",held.clone(),None);
 show("caller",Some(x.clone()),None);
 x[0]=77;
 show("key",r.snapshot_Key(),None);
 let (v,e)=r.copy_in_byte_error_Get(Some(&[5]));show("get",v,e);
 let (v,e)=r.copy_in_byte_error_Get(Some(&[9]));show("partial",v,e);
 let (v,e)=r.copy_in_byte_error_Get(None);show("nil key",v,e);
 let (v,e)=r.copy_in_byte_error_Get(Some(&[]));show("empty key",v,e);
 show("put nil",r.copy_in_snapshot_Put(None,0,None),None);
 let (v,e)=r.copy_in_byte_error_Get(Some(&[5]));show("nil value",v,e);
 show("put empty",r.copy_in_snapshot_Put(Some(&[]),0,Some(&[])),None);
 let (v,e)=r.copy_in_byte_error_Get(Some(&[5]));show("empty value",v,e);
 show("held",held,None);
 eprintln!("close {} {}",r.call_Close(),r.call_Close());
 let (v,e)=r.copy_in_byte_error_Get(Some(&[5]));show("closed",v,e);
}
