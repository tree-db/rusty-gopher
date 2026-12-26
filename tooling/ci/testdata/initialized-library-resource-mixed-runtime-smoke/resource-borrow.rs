use go2rust_output::GoLibrarySession;
fn main(){
 let mut s=GoLibrarySession::initialize().unwrap();
 let(h,e)=s.open_error_Open(1);assert!(e.is_some());
 let mut first=h.unwrap();
 let _second=s.open_error_Open(2);
 let _value=first.call_Read();
}
