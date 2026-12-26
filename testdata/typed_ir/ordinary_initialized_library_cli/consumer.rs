use go2rust_output::GoLibrarySession;

fn main() {
    if std::env::args().nth(1).as_deref()==Some("poison") {
        std::panic::set_hook(Box::new(|_| {}));
        let mut session=GoLibrarySession::initialize().expect("initial session");
        let result=std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| session.call_Divide(0)));
        assert!(result.is_err(),"expected actual generated division failure");
        let next=std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| session.call_Read()))
            .expect_err("poisoned session unexpectedly permitted another public call");
        let message=next.downcast_ref::<&'static str>().copied().or_else(||next.downcast_ref::<String>().map(String::as_str));
        assert_eq!(message,Some("Go library session poisoned"));
        eprintln!("poison caught true");
        eprintln!("poison next true");
        return;
    }
    let mut session=GoLibrarySession::initialize().expect("initial session");
    eprintln!("value {}",session.call_Read());
    eprintln!("division {}",session.call_Divide(7));
    eprintln!("advance {}",session.call_Advance(3));
    eprintln!("division {}",session.call_Divide(-5));
}
