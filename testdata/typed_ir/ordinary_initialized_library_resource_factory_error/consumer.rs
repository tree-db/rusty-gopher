use go2rust_output::{GoLibrarySession,GoLibraryHandle,GoLibraryErrorClass};
fn show(mode:i64,h:&Option<GoLibraryHandle<'_>>,e:Option<GoLibraryErrorClass>){
 let cls=e.map(|e|{assert_eq!(e.package,"example.org/resourcefactorypair/lib");e.variable}).unwrap_or("nil");
 eprintln!("open {mode} {} {cls}",h.is_none());
}
fn main(){
 let mut s=GoLibrarySession::initialize().unwrap();
 let (h,e)=s.open_error_Open(0);show(0,&h,e);assert!(h.is_none());drop(h);
 let (h,e)=s.open_error_Open(1);show(1,&h,e);let mut r=h.unwrap();
 eprintln!("partial read {}",r.call_Read());
 eprintln!("partial divide {}",r.call_Divide(2));
 eprintln!("partial set {}",r.call_Set(19));
 eprintln!("partial new {}",r.call_Read());
 eprintln!("partial close {} {}",r.call_Close(),r.call_Close());drop(r);
 let (h,e)=s.open_error_Open(2);show(2,&h,e);let mut r=h.unwrap();
 eprintln!("success read {}",r.call_Read());
 eprintln!("success close {}",r.call_Close());drop(r);
 let (h,e)=s.open_error_Open(3);show(3,&h,e);assert!(h.is_none());
}
