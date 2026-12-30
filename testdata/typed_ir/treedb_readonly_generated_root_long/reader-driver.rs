//! Authored private long-fixture driver over generated-root and generated-leaf bounded reader.
//! Key-only input; expected values never enter this binary.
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

fn observe(dir:&Path,queries:&[Vec<u8>],verify:bool,out:&mut impl Write)->Result<(),String>{
    let mut db=Reader::open(dir,OpenOptions{verify_checksums:verify,..OpenOptions::default()}).map_err(reader_error)?;
    writeln!(out,"reader_open {verify} true").map_err(reader_error)?;
    for k in queries{
        let v=db.get(k).map_err(reader_error)?;let has=db.has(k).map_err(reader_error)?;
        if has!=v.is_some(){return Err("Get/Has presence mismatch".into());}
        writeln!(out,"point {verify} {} {} {} {}",bytes_hex(k),bytes_hex(v.as_deref().unwrap_or(&[])),v.is_none(),has).map_err(reader_error)?;
    }
    scan(&db,verify,"forward",None,None,false,false,out)?;
    scan(&db,verify,"reverse",None,None,true,false,out)?;
    scan(&db,verify,"long-B-forward",Some(b"long/B/"),Some(b"long/C/"),false,false,out)?;
    scan(&db,verify,"long-B-reverse",Some(b"long/B/"),Some(b"long/C/"),true,false,out)?;
    let c1=db.close().is_ok();let c2=db.close().is_ok();
    // A real known key in the query roster; after Close any key must
    // fail. The native observer uses the actual authored first key.
    let k=queries.iter().find(|x|x.len()==204).ok_or("missing long query")?;
    let get=matches!(db.get(k),Err(ReaderError::Closed));
    let has=matches!(db.has(k),Err(ReaderError::Closed));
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
    if args.len()!=3{return Err("expected private native database root and exact key-only query roster".into());}
    let keys=fs::read_to_string(&args[2]).map_err(reader_error)?;
    if !keys.ends_with('\n'){return Err("key-only query roster incomplete".into());}
    let queries:Vec<_>=keys.lines().map(parse_hex).collect::<Result<_,_>>()?;
    if queries.is_empty()||queries.windows(2).any(|p|p[0]>=p[1])||!queries[0].is_empty()||queries.iter().filter(|x|x.len()==204).count()<381{
        return Err("different sorted unique long query roster".into());
    }
    let mut out=io::BufWriter::new(io::stderr().lock());
    observe(Path::new(&args[1]),&queries,true,&mut out)?;
    observe(Path::new(&args[1]),&queries,false,&mut out)?;
    writeln!(out,"reader_done true").map_err(reader_error)?;
    out.flush().map_err(reader_error)
}
pub(crate) fn run_reader()->ExitCode{
    match run(){
        Ok(())=>match crate::generated_keyflags::write_ledger().and_then(|_|crate::generated_root::write_root_ledger()){
            Ok(())=>ExitCode::SUCCESS,
            Err(e)=>{eprintln!("private generated leaf/root ledger: {e}");ExitCode::FAILURE},
        },
        Err(e)=>{eprintln!("{e}");ExitCode::FAILURE}
    }
}
