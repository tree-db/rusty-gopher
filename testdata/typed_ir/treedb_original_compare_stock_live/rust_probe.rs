mod go_memory;
mod go_memory_types;
mod go_callable;
@EXTRA@
mod root;
use go_memory::Slice;
fn dump(s:&Slice<u8>)->String{
    let bytes=(0..s.len()).map(|i|format!("{:02x}",s.index_place(i).load())).collect::<Vec<_>>().join("");
    format!("{}/{}/{}/{}",s.is_nil(),s.len(),s.cap(),bytes)
}
fn main(){
    let v=|x:Vec<u8>|Slice::literal(x);
    let probe=|label:&str,a:Slice<u8>,b:Slice<u8>|{
        let order=root::@METHOD@(a.clone(),b.clone());
        eprintln!("{}\t{}\t{}\t{}",label,dump(&a),dump(&b),order);
    };
    probe("nil-nil",Slice::default(),Slice::default());
    probe("nil-empty",Slice::default(),v(vec![]));
    probe("empty-zero",v(vec![]),v(vec![0]));
    probe("prefix",v(vec![0,255]),v(vec![0,255,0]));
    probe("unsigned-short",v(vec![255]),v(vec![128]));
    probe("unsigned-reverse",v(vec![128]),v(vec![255]));
    probe("word-equal",v(vec![1,2,3,4,5,6,7,8]),v(vec![1,2,3,4,5,6,7,8]));
    probe("word-first",v(vec![0,255,255,255,255,255,255,255]),v(vec![128,0,0,0,0,0,0,0]));
    probe("word-last",v(vec![1,2,3,4,5,6,7,255]),v(vec![1,2,3,4,5,6,7,128]));
    probe("word-unsigned",v(vec![255,0,0,0,0,0,0,0]),v(vec![127,255,255,255,255,255,255,255]));
    probe("word-vs-prefix",v(vec![1,2,3,4,5,6,7,8]),v(vec![1,2,3,4,5,6,7]));
    let a=v(vec![99,1,2,3,4,5,6,7,8,99]);
    let b=v(vec![77,1,2,3,4,5,6,7,8,66,55]);
    probe("word-shifted",a.view(Some(1),Some(9),None),b.view(Some(1),Some(9),None));
    b.index_place(8).store(9);
    probe("word-shifted-last",a.view(Some(1),Some(9),None),b.view(Some(1),Some(9),None));
    let tail=v(vec![1,255,255,255,255,255,255,255]);
    probe("cap-tail",tail.view(None,Some(1),None),v(vec![1,0,0,0,0,0,0,0]));
}
