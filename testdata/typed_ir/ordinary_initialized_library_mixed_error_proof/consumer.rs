use go2rust_output::{GoLibrarySession,GoLibraryErrorClass};
fn show(label:&str,v:Option<Vec<u8>>,e:Option<GoLibraryErrorClass>){
 let class=e.map(|e|{assert_eq!(e.package,"example.org/mixederrorproof/lib");e.variable}).unwrap_or("nil");
 let nil=v.is_none();let hex=v.unwrap_or_default().iter().map(|b|format!("{b:02x}")).collect::<String>();
 eprintln!("{label} {nil} {hex} {class}");
}
fn main(){
 let mut s=GoLibrarySession::initialize().unwrap();
 let (held,e)=s.byte_error_Direct(0);show("start",held.clone(),e);
 let mut key=vec![8,255];let (v,e)=s.copy_in_byte_error_Via(Some(&key),true);show("via other",v,e);show("caller",Some(key.clone()),None);
 let (v,e)=s.byte_error_Direct(3);show("direct loop",v,e);show("held original",held.clone(),None);
 key[0]=41;let(v,e)=s.copy_in_byte_error_Via(Some(&key),false);show("via nil",v,e);show("caller changed",Some(key.clone()),None);
 let(v,e)=s.byte_error_Direct(-1);show("direct nil",v,e);
 let(v,e)=s.copy_in_byte_error_Via(None,true);show("via absent",v,e);show("held final",held,None);
}
