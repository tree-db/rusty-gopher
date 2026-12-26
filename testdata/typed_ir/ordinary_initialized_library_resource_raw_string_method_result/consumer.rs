use go2rust_output::GoLibrarySession;
fn hex(x:&[u8])->String{x.iter().map(|b|format!("{b:02x}")).collect()}
fn main(){
 let mut session=GoLibrarySession::initialize().unwrap();
 let(h,e)=session.open_raw_string_error_Open(&[],false);
 let missing=e.map(|x|{assert_eq!(x.package,"example.org/resourcerawstringmethodresult/lib");x.variable=="Missing"}).unwrap_or(false);
 eprintln!("missing {} {missing}",h.is_none());drop(h);
 let mut caller=vec![0xf4,0,0x83,0x7b];
 let(h,e)=session.open_raw_string_error_Open(&caller,true);assert!(e.is_none());let mut r=h.unwrap();
 let mut held=r.raw_string_Value();let mut alias=r.raw_string_AliasValue();
 eprintln!("initial {} alias {} len {}",hex(&held),hex(&alias),r.call_Length());
 caller[0]=0x44;held[1]=0x55;alias[2]=0x66;
 eprintln!("caller {} held {} alias {}",hex(&caller),hex(&held),hex(&alias));
 eprintln!("retained {} alias {}",hex(&r.raw_string_Value()),hex(&r.raw_string_AliasValue()));
 eprintln!("close {} {}",r.call_Close(),r.call_Close());
 eprintln!("closed len {} alias {}",r.raw_string_Value().len(),hex(&r.raw_string_AliasValue()));
 drop(r);
 let(h,e)=session.open_raw_string_error_Open(&[],true);assert!(e.is_none());let mut empty=h.unwrap();
 eprintln!("empty {} {}",empty.raw_string_Value().len(),empty.raw_string_AliasValue().len());
 eprintln!("held {} alias {}",hex(&held),hex(&alias));
}
