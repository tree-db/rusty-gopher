use go2rust_output::go_string::Str;
fn main(){
 let whole=Str::new(b"prefix\xffraw");
 let view=whole.view(Some(6),None);
 assert_eq!(format!("{:?}",view),"Str([255, 114, 97, 119])");
 assert_eq!(whole.bytes(),b"prefix\xffraw");
 let extended=view.clone()+&Str::new(b".");
 assert_eq!(view.bytes(),b"\xffraw");
 assert_eq!(extended.bytes(),b"\xffraw.");
 assert_eq!(format!("{:?}",extended),"Str([255, 114, 97, 119, 46])");
 println!("visible-only Debug, raw view, COW after clone, original unmodified");
}
