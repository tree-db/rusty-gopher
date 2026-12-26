use go2rust_output::GoLibrarySession;
use std::panic::{catch_unwind,AssertUnwindSafe};
fn main(){
 std::panic::set_hook(Box::new(|_|{}));
 let mut s=GoLibrarySession::initialize().unwrap();
 let first=catch_unwind(AssertUnwindSafe(||{let _=s.open_raw_string_error_Open(&[255,0],5,&[128]);}));
 let fault=first.expect_err("actual factory body must divide by zero");
 let cause=fault.downcast_ref::<&str>().map(|s|*s).or_else(||fault.downcast_ref::<String>().map(|s|s.as_str()));
 assert_eq!(cause,Some("attempt to divide by zero"));
 eprintln!("factory division panic true");
 let next=catch_unwind(AssertUnwindSafe(||{let _=s.open_raw_string_error_Open(&[],2,&[]);}));
 let failure=next.expect_err("poisoned factory session must refuse");
 let text=failure.downcast_ref::<&str>().map(|s|*s).or_else(||failure.downcast_ref::<String>().map(|s|s.as_str()));
 assert_eq!(text,Some("Go library session poisoned"));eprintln!("next factory poisoned true");
}
