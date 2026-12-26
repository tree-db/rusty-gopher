use go2rust_output::GoLibrarySession;
fn hex(x:&[u8])->String{x.iter().map(|b|format!("{b:02x}")).collect()}
fn main(){
 let mut session=GoLibrarySession::initialize().unwrap();
 let(h,e)=session.open_raw_string_error_Open(&[0xd6,0,0xf1],true);
 assert!(e.is_none());let mut r=h.unwrap();
 let mut caller=vec![0x90,0x6d,0,0xff];
 let mut old=r.raw_string_in_Put(&caller,17,&caller);
 eprintln!("put old {} key {} tag {} revision {}",hex(&old),hex(&r.raw_string_Key()),hex(&r.raw_string_Tag()),r.call_Revision());
 caller[0]=0x33;old[0]=0x44;
 eprintln!("caller {} old {} retained {} {}",hex(&caller),hex(&old),hex(&r.raw_string_Key()),hex(&r.raw_string_Tag()));
 let original=[0x90,0x6d,0,0xff];
 eprintln!("match {} {}",r.raw_string_in_Match(&original,&original),r.raw_string_in_Match(&caller,&original));
 let mut other=vec![0x82,0,0xfd];
 let mut saved=r.raw_string_in_Put(&[],22,&other);
 eprintln!("replace old {} keylen {} tag {} revision {}",hex(&saved),r.raw_string_Key().len(),hex(&r.raw_string_Tag()),r.call_Revision());
 other[2]=0x11;saved[1]=0x55;
 eprintln!("after {} held {} tag {}",hex(&other),hex(&saved),hex(&r.raw_string_Tag()));
 eprintln!("match empty {} {}",r.raw_string_in_Match(&[],&[0x82,0,0xfd]),r.raw_string_in_Match(&[],&other));
 let mut tag=r.raw_string_Tag();tag[0]=0x66;
 eprintln!("copy {} retained {} original old {}",hex(&tag),hex(&r.raw_string_Tag()),hex(&old));
}
