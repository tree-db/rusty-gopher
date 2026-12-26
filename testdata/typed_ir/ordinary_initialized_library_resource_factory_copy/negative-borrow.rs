use go2rust_output::GoLibrarySession;
fn main(){
 let mut s=GoLibrarySession::initialize().unwrap();
 let (h,e)=s.open_copy_in_error_Open(Some(&[1]),1,Some(&[2]));
 assert!(e.is_some());
 let mut first=h.unwrap();
 let _second=s.open_copy_in_error_Open(None,2,None);
 let _retained=first.snapshot_Key();
}
