use go2rust_output::{GoLibrarySession,GoLibraryErrorClass};
fn show(label:&str,v:Option<Vec<u8>>,e:Option<GoLibraryErrorClass>){
 let cls=e.map(|e|{assert_eq!(e.package,"example.invalid/initialized-library-resource-mixed-runtime-smoke");e.variable}).unwrap_or("nil");
 let nil=v.is_none();
 let raw=v.unwrap_or_default().iter().map(|b|format!("{b:02x}")).collect::<String>();
 println!("{label} {nil} {raw} {cls}");
}
fn main(){
 let mut s=GoLibrarySession::initialize().unwrap();
 let(held,e)=s.byte_error_Direct(0);show("direct",held.clone(),e);
 let(v,e)=s.byte_error_Via(1);show("flow",v,e);
 let(v,e)=s.byte_error_Direct(2);show("loop",v,e);
 let(v,e)=s.byte_error_Via(-1);show("empty",v,e);
 let(v,e)=s.byte_error_Direct(-1);show("nil",v,e);
 show("held",held,None);
 let(v,e)=s.byte_error_Via(0);show("flow ok",v,e);
}
