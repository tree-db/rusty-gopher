use go2rust_output::GoLibrarySession;
use std::panic::{catch_unwind,AssertUnwindSafe};
fn main(){
 std::panic::set_hook(Box::new(|_|{}));
 let mut s=GoLibrarySession::initialize().unwrap();
 let panic=catch_unwind(AssertUnwindSafe(||{let _=s.open_copy_in_error_Open(Some(&[7]),5,Some(&[9]));}));
 assert!(panic.is_err());eprintln!("factory panic true");
 let next=catch_unwind(AssertUnwindSafe(||{let _=s.open_copy_in_error_Open(None,2,None);}));
 let failure=next.expect_err("poisoned factory session must refuse");
 let text=failure.downcast_ref::<&str>().map(|s|*s).or_else(||failure.downcast_ref::<String>().map(|s|s.as_str()));
 assert_eq!(text,Some("Go library session poisoned"));
 eprintln!("next factory poisoned true");
}
