mod go_memory;
mod heap_classes;
use go_memory::{Slice,qualified_heap_capacity};
use heap_classes::GO_CLASSES;
fn copy(row:&Slice<u8>,dst:&Slice<u8>)->Slice<u8>{
    if row.is_nil(){return Slice::default()}
    dst.view(None,Some(0),None).append_slice(row,|old,new_len|qualified_heap_capacity(old,new_len,1,false,GO_CLASSES))
}
fn main(){
    for n in [-1i64,0,1,2,3,7,8,9,16,31,32,33,63,64,127,128,255,256,257,511,512,513,1024,4097]{
        let v=if n<0{Slice::default()}else{let v=Slice::make(n,n);for j in 0..n{v.set(j,(j*17+3) as u8)}v};
        let out=copy(&v,&Slice::default());
        let escaped=out.clone();
        if out.len()==0{eprintln!("nil-copy {} {} {} {}",n,out.is_nil(),out.len(),out.cap());continue}
        let first=out.get(0);let last=out.get(out.len()-1);
        out.set(0,99);
        eprintln!("nil-copy {} {} {} {} {} {} {} {} {}",n,out.is_nil(),out.len(),out.cap(),first,last,v.get(0),out.get(0),escaped.get(0));
    }
    for cap_hint in [2i64,8,257]{
        let dst=Slice::make(0,cap_hint);
        let backing=dst.view(None,Some(cap_hint),None);
        backing.set(0,11);
        let v=Slice::make(3,3);v.set(0,17);v.set(1,18);v.set(2,19);
        let out=copy(&v,&dst);
        let escaped=out.clone();
        out.set(0,77);
        eprintln!("reuse-or-grow {} {} {} {} {} {} {} {}",cap_hint,out.len(),out.cap(),backing.get(0),out.get(0),out.get(2),v.get(0),escaped.get(0));
    }
}
