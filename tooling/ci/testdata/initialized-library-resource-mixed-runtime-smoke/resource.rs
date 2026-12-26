use go2rust_output::{GoLibrarySession,GoLibraryHandle,GoLibraryErrorClass};
fn show(mode:i64,h:&Option<GoLibraryHandle<'_>>,e:Option<GoLibraryErrorClass>){
 let cls=e.map(|e|{assert_eq!(e.package,"example.invalid/initialized-library-resource-mixed-runtime-smoke");e.variable}).unwrap_or("nil");
 println!("open {mode} {} {cls}",h.is_none());
}
fn main(){
 let mut s=GoLibrarySession::initialize().unwrap();
 let(h,e)=s.open_error_Open(0);show(0,&h,e);assert!(h.is_none());drop(h);
 let(h,e)=s.open_error_Open(1);show(1,&h,e);let mut r=h.unwrap();
 println!("partial {} {}",r.call_Read(),r.call_Divide(1));
 println!("close {} {}",r.call_Close(),r.call_Close());drop(r);
 let(h,e)=s.open_error_Open(2);show(2,&h,e);let mut r=h.unwrap();println!("success {}",r.call_Read());
}
