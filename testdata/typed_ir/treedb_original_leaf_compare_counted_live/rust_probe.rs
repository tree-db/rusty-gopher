#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_memory_types;
mod go_callable;
mod root;
use go_memory::Slice;
struct Desc{nil:bool,lo:usize,hi:usize,raw:Vec<u8>}
fn raw_hex(x:&str)->Vec<u8>{
    assert!(x.len()%2==0&&x.bytes().all(|b|b.is_ascii_digit()||(b'a'..=b'f').contains(&b)));
    (0..x.len()).step_by(2).map(|i|u8::from_str_radix(&x[i..i+2],16).unwrap()).collect()
}
fn desc(parts:&[&str])->Desc{
    assert_eq!(parts.len(),4);
    let nil=match parts[0]{"true"=>true,"false"=>false,_=>panic!("different nil descriptor")};
    let lo:usize=parts[1].parse().unwrap();let hi:usize=parts[2].parse().unwrap();
    let raw=raw_hex(parts[3]);assert!(lo<=hi&&hi<=raw.len());
    if nil{assert_eq!((raw.len(),lo,hi),(0,0,0));}
    Desc{nil,lo,hi,raw}
}
fn owned(d:&Desc)->(Slice<u8>,Slice<u8>){
    if d.nil{return (Slice::default(),Slice::default());}
    let whole=if d.raw.is_empty(){Slice::make(0,0)}else{Slice::literal(d.raw.clone())};
    let view=whole.view(Some(d.lo as i64),Some(d.hi as i64),None);
    (view,whole)
}
fn unchanged(d:&Desc,v:&Slice<u8>,whole:&Slice<u8>)->bool{
    v.is_nil()==d.nil&&v.len()==(d.hi-d.lo) as i64&&v.cap()==(d.raw.len()-d.lo) as i64&&
        v.to_vec().as_slice()==&d.raw[d.lo..d.hi]&&whole.to_vec()==d.raw
}
fn main(){
    let args:Vec<_>=std::env::args_os().collect();assert_eq!(args.len(),2);
    let matrix=std::fs::read_to_string(&args[1]).unwrap();
    let mut rows=0;
    for line in matrix.lines(){
        let f:Vec<_>=line.split('\t').collect();assert_eq!(f.len(),10);
        let a=desc(&f[1..5]);let b=desc(&f[5..9]);
        let distinct=f[9].parse::<i64>().unwrap();
        let (av,aw)=owned(&a);let (bv,bw)=owned(&b);
        let want=match a.raw[a.lo..a.hi].cmp(&b.raw[b.lo..b.hi]){
            std::cmp::Ordering::Less=>-1i64,std::cmp::Ordering::Equal=>0,std::cmp::Ordering::Greater=>1,
        };
        assert_eq!(want,distinct);
        let got=root::@METHOD@(av.clone(),bv.clone());
        let same=unchanged(&a,&av,&aw)&&unchanged(&b,&bv,&bw);
        eprintln!("{}|{}|{}|{}",f[0],want,got,same);
        assert_eq!(got,want);assert!(same);rows+=1;
    }
    assert_eq!(rows,572);
}
