use go2rust_output::GoLibrarySession;

fn observation(s:&mut GoLibrarySession,label:&str,a:Option<&[i8]>,marker:i8,b:Option<&[i8]>,want:i64) {
    let before_a=a.map(|x|x.to_vec());
    let before_b=b.map(|x|x.to_vec());
    let got=s.copy_in_int8_Inspect(a,marker,b);
    assert_eq!(got,want);
    assert_eq!(a.map(|x|x.to_vec()),before_a);
    assert_eq!(b.map(|x|x.to_vec()),before_b);
    println!("{} {}",label,got);
}
fn main(){
    let mut s=GoLibrarySession::initialize().expect("first signed session");
    assert!(GoLibrarySession::initialize().is_none());
    observation(&mut s,"nil-nil",None,0,None,3);
    observation(&mut s,"empty-nil",Some(&[]),0,None,2);
    observation(&mut s,"nil-empty",None,0,Some(&[]),1);
    observation(&mut s,"empty-empty",Some(&[]),0,Some(&[]),0);
    let shared=[127i8,-128];
    observation(&mut s,"shared",Some(&shared),-1,Some(&shared),-990673);
    let left=[51i8,9,-128,-77];
    let right=[44i8,-128,127,23];
    observation(&mut s,"offset",Some(&left[1..3]),127,Some(&right[1..3]),127009072);
    observation(&mut s,"negative",None,-128,Some(&[-128]),-127990127);
    let mut saved=[127i8,-128,12];
    assert_eq!(s.copy_in_int8_Hold(Some(&saved)),127);
    saved[0]=-9;
    assert_eq!(saved,[-9,-128,12]);
    assert_eq!(s.copy_in_int8_Read(Some(&[7])),134);
    assert_eq!(s.copy_in_int8_Read(None),127);
    assert_eq!(s.copy_in_int8_Read(Some(&[])),127);
    println!("retained {} {} {}",s.copy_in_int8_Read(Some(&[7])),s.copy_in_int8_Read(None),s.copy_in_int8_Read(Some(&[])));
}
