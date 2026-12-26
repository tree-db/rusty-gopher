use go2rust_output::GoLibrarySession;
fn main(){
 let mut s=GoLibrarySession::initialize().unwrap();
 let mut first=s.open_Open(true).unwrap();
 let _second=s.open_Open(true);
 let _value_and_error=first.copy_in_byte_error_Get(Some(&[1]));
}
