//! Original public observer operations expressed over the explicit bounded
//! Rust Reader; expected values never enter this binary.
mod go_memory;
mod go_native_local_inventory;
mod codec;
mod vlog_read;
mod leaf_read;
mod root_read;
mod root_v1;
mod reader;
use crate::reader::{Reader,ReaderError,OpenOptions};
use crate::root_v1::V1Fault;
use std::{env,fs,io::{self,Write},path::Path,process::ExitCode};

fn bytes_hex(b:&[u8])->String{
    const TABLE:&[u8]=b"0123456789abcdef";
    let mut buf=Vec::with_capacity(b.len()*2);
    for &x in b{buf.push(TABLE[(x>>4)as usize]);buf.push(TABLE[(x&15)as usize]);}
    String::from_utf8(buf).unwrap()
}
fn parse_hex(s:&str)->Result<Vec<u8>,String>{
    let b=s.as_bytes();if b.len()%2!=0{return Err("odd key hex length".into());}
    fn n(x:u8)->Option<u8>{match x{b'0'..=b'9'=>Some(x-b'0'),b'a'..=b'f'=>Some(x-b'a'+10),_=>None}}
    b.chunks_exact(2).map(|p|Ok((n(p[0]).ok_or("key hex")?<<4)|n(p[1]).ok_or("key hex")?)).collect::<Result<_,&str>>().map_err(str::to_owned)
}
fn reader_error(e:impl std::fmt::Debug)->String{format!("{e:?}")}
fn scan(db:&Reader,verify:bool,tag:&str,start:Option<&[u8]>,end:Option<&[u8]>,reverse:bool,keys_only:bool,out:&mut impl Write)->Result<(),String>{
    let mut iter=if reverse{db.reverse_iterator(start,end)}else{db.iterator(start,end)}.map_err(reader_error)?;
    let mut n=0;
    while iter.valid(){
        if keys_only{writeln!(out,"scan_key {verify} {tag} {}",bytes_hex(iter.key().map_err(reader_error)?))}
        else{writeln!(out,"scan_row {verify} {tag} {} {}",bytes_hex(&iter.key_copy().map_err(reader_error)?),bytes_hex(&iter.value_copy().map_err(reader_error)?))}
            .map_err(reader_error)?;
        n+=1;iter.next();
    }
    let clean=iter.error().is_none();let closed=iter.close().is_ok();
    writeln!(out,"scan_done {verify} {tag} {n} {clean} {closed}").map_err(reader_error)?;
    if clean&&closed{Ok(())}else{Err("reader iterator error".into())}
}
fn observe(dir:&Path,keys:&[Vec<u8>],verify:bool,out:&mut impl Write)->Result<(),String>{
    let mut db=Reader::open(dir,OpenOptions{verify_checksums:verify,..OpenOptions::default()}).map_err(reader_error)?;
    writeln!(out,"reader_open {verify} true").map_err(reader_error)?;
    for k in keys{
        let v=db.get(k).map_err(reader_error)?;let has=db.has(k).map_err(reader_error)?;
        writeln!(out,"point {verify} {} {} {} {}",bytes_hex(k),bytes_hex(v.as_deref().unwrap_or(&[])),v.is_some(),has).map_err(reader_error)?;
    }
    for k in [b"".as_slice(),b"0000",b"alpha/9999",b"zzz/missing",b"alpha/0005",b"beta/0042",b"gamma/0199"]{
        let v=db.get(k).map_err(reader_error)?;let has=db.has(k).map_err(reader_error)?;
        writeln!(out,"miss {verify} {} {} {}",bytes_hex(k),v.is_none(),has).map_err(reader_error)?;
    }
    scan(&db,verify,"forward",None,None,false,false,out)?;
    scan(&db,verify,"prefix_forward",Some(b"beta/"),Some(b"beta0"),false,true,out)?;
    scan(&db,verify,"reverse",None,None,true,false,out)?;
    scan(&db,verify,"prefix_reverse",Some(b"beta/"),Some(b"beta0"),true,true,out)?;
    let c1=db.close().is_ok();let c2=db.close().is_ok();
    let get=matches!(db.get(b"alpha/0000"),Err(ReaderError::Closed));
    let has=matches!(db.has(b"alpha/0000"),Err(ReaderError::Closed));
    let iter=matches!(db.iterator(None,None),Err(ReaderError::Closed));
    writeln!(out,"reader_closed {verify} {c1} {c2} {get} {has} {iter}").map_err(reader_error)?;
    if c1&&c2&&get&&has&&iter{Ok(())}else{Err("close/closed operation mismatch".into())}
}
fn run()->Result<(),String>{
    let args:Vec<_>=env::args_os().collect();
    if args.len()==4&&args[1]=="--expect-open-error"{
        let result=Reader::open(Path::new(&args[2]),OpenOptions::default());
        let kind=args[3].to_str().ok_or("bad error name")?;
        let matched=match (kind,result){
            ("lock",Err(ReaderError::Locked))|("wal",Err(ReaderError::RecoveryRequired))|
            ("store",Err(ReaderError::StoreMismatch))|("root",Err(ReaderError::Root(V1Fault::NoValidRoot)))|
            ("manifest",Err(ReaderError::Root(V1Fault::UnsupportedResourceProfile)))=>true,
            _=>false,
        };
        if !matched{return Err(format!("different expected actual Open refusal {kind}"));}
        eprintln!("actual_open_refused {kind}");return Ok(());
    }
    if args.len()!=3{return Err("expected local database root and key-only hex roster".into());}
    let keys=fs::read_to_string(&args[2]).map_err(reader_error)?;
    let keys:Vec<_>=keys.lines().map(parse_hex).collect::<Result<_,_>>()?;
    let mut out=io::BufWriter::new(io::stderr().lock());
    observe(Path::new(&args[1]),&keys,true,&mut out)?;
    observe(Path::new(&args[1]),&keys,false,&mut out)?;
    writeln!(out,"reader_done true").map_err(reader_error)?;
    out.flush().map_err(reader_error)
}
fn main()->ExitCode{match run(){Ok(())=>ExitCode::SUCCESS,Err(e)=>{eprintln!("{e}");ExitCode::FAILURE}}}
