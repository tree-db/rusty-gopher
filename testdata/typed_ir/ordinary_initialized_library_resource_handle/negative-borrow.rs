use go2rust_output::GoLibrarySession;
fn main() {
    let mut s=GoLibrarySession::initialize().unwrap();
    let mut first=s.open_Open(1,true).unwrap();
    let _second=s.open_Open(2,true);
    println!("{}",first.call_Epoch());
}
