use go2rust_output::GoLibrarySession;
use std::panic::{catch_unwind,AssertUnwindSafe};
fn main(){
 std::panic::set_hook(Box::new(|_|{}));
 let mut s=GoLibrarySession::initialize().unwrap();
 let(h,e)=s.open_error_Open(1);assert_eq!(e.unwrap().variable,"Other");let mut h=h.unwrap();
 assert_eq!(h.call_Read(),11);
 let first=catch_unwind(AssertUnwindSafe(||{let _=h.call_Divide(0);}));
 let fault=first.expect_err("receiver body must panic");
 let cause=fault.downcast_ref::<&str>().map(|s|*s).or_else(||fault.downcast_ref::<String>().map(|s|s.as_str()));
 assert_eq!(cause,Some("attempt to divide by zero"));drop(h);
 let next=catch_unwind(AssertUnwindSafe(||{let _=s.open_error_Open(2);}));
 let failure=next.expect_err("poisoned session must refuse");
 let msg=failure.downcast_ref::<&str>().map(|s|*s).or_else(||failure.downcast_ref::<String>().map(|s|s.as_str()));
 assert_eq!(msg,Some("Go library session poisoned"));
 println!("receiver poison retained");
}
