use go2rust_output::GoLibrarySession;
fn main(){
 let mut s=GoLibrarySession::initialize().unwrap();
 let (h,error)=s.open_error_Open(1);
 assert!(error.is_some());
 let mut first=h.unwrap();
 let _second=s.open_error_Open(2);
 let _actual=first.call_Read();
}
