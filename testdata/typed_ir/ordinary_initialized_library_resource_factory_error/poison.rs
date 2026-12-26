use go2rust_output::GoLibrarySession;
use std::panic::{catch_unwind,AssertUnwindSafe};
fn main(){
 std::panic::set_hook(Box::new(|_|{}));
 let mut s=GoLibrarySession::initialize().unwrap();
 let (h,e)=s.open_error_Open(1);
 assert_eq!(e.unwrap().variable,"Other");
 let mut r=h.unwrap();
 eprintln!("partial init {}",r.call_Read());
 let receiver_panic=catch_unwind(AssertUnwindSafe(||{let _=r.call_Divide(0);}));
 assert!(receiver_panic.is_err());eprintln!("receiver panic true");drop(r);
 let next=catch_unwind(AssertUnwindSafe(||{let _=s.open_error_Open(2);}));
 let failure=next.expect_err("poisoned session must refuse next factory");
 let message=failure.downcast_ref::<&str>().map(|s|*s).or_else(||failure.downcast_ref::<String>().map(|s|s.as_str()));
 assert_eq!(message,Some("Go library session poisoned"));eprintln!("next factory poisoned true");
}
