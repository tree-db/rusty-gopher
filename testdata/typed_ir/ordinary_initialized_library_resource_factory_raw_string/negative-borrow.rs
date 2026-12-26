use go2rust_output::GoLibrarySession;
fn main(){
 let mut s=GoLibrarySession::initialize().unwrap();
 let (h,e)=s.open_raw_string_error_Open(&[255],1,&[]);
 assert!(e.is_some());let mut first=h.unwrap();
 let _second=s.open_raw_string_error_Open(&[],2,&[]);
 let _retained=first.snapshot_RawKey();
}
