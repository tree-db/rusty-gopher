use go2rust_output::GoLibrarySession;

fn main(){
    let mut session=GoLibrarySession::initialize().expect("initial session");
    for code in [0u8,1,2,3,2] {
        let (missing,other,nil_value)=session.call_Classify(code);
        eprintln!("status {code} {missing} {other} {nil_value}");
    }
    eprintln!("alias {}",session.call_Alias());
}
