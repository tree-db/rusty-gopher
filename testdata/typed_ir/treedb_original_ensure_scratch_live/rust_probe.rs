mod go_memory;
mod go_memory_types;
mod root;
use go_memory::{Ptr,Slice};
use go_memory_types::@RECORD@;
use std::panic::{catch_unwind,AssertUnwindSafe};

fn bytes(s:&Slice<u8>)->String{
    (0..s.len()).map(|i|format!("{:02x}",s.index_place(i).load())).collect::<Vec<_>>().join("")
}
fn dump(s:&Slice<u8>)->String{format!("{}/{}/{}/{}",s.is_nil(),s.len(),s.cap(),bytes(s))}
fn same(a:&Slice<u8>,b:&Slice<u8>)->bool{
    a.len()>0&&b.len()>0&&a.index_place(0).address().same(&b.index_place(0).address())
}
fn main(){
    std::panic::set_hook(Box::new(|_|{}));
    let receiver=Ptr::new(@RECORD@::default());
    let scratch=receiver.deref_place().field(11,|r| &r.f_11_g_keyScratch,|r| &mut r.f_11_g_keyScratch);
    let fixed=receiver.deref_place().field(12,|r| &r.f_12_g_fixedScratch,|r| &mut r.f_12_g_fixedScratch);
    let observe=|name:&str,size:i64|{
        let prior=scratch.load();let old=bytes(&prior);
        let result=catch_unwind(AssertUnwindSafe(||root::@METHOD@(receiver.clone(),size)));
        let (out,bad)=match result{Ok(v)=>(v,false),Err(_)=>(Slice::default(),true)};
        let current=scratch.load();
        let aliases=same(&out,&current);let reused=same(&prior,&current);
        if out.len()>0{out.index_place(0).store(0x7e);}
        eprintln!("{}\t{}\t{}\t{}\t{}\t{}\t{}/{}\t{}/{}",name,size,bad,dump(&prior),dump(&out),dump(&current),aliases,reused,old,bytes(&prior));
    };
    observe("nil-zero",0);
    fixed.store(true);
    observe("nil-fixed",1);
    fixed.store(false);
    observe("nil-grow",3);
    observe("grown-zero",0);
    let full=Slice::literal(vec![11,22,33,44,55]);scratch.store(full.view(None,Some(2),None));
    observe("reuse-grow",4);
    observe("reuse-shrink",1);
    observe("replace-grow",6);
    observe("negative",-1);
    fixed.store(true);
    observe("fixed-reuse",4);
    observe("fixed-reject",7);
    observe("fixed-zero",0);
}
