//! Authored private long-fixture driver over generated-root and generated-leaf bounded reader.
//! Key-only input; expected values never enter this binary.
use crate::reader::{Reader,ReaderError,OpenOptions};
use crate::root_v1::V1Fault;
use std::{cell::RefCell,env,fs,io::{self,Write},path::Path,process::ExitCode};
use sha2::{Digest,Sha256};
struct RouteTag{boundary:usize,kind:String,key:Vec<u8>}
struct ActiveRoute{verify:bool,method:&'static str,boundary:usize,kind:String,key:Vec<u8>,digest:Option<String>,root:Option<String>}
thread_local!{
    static ACTIVE_ROUTE:RefCell<Option<ActiveRoute>>=const{RefCell::new(None)};
    static ROUTE_ROWS:RefCell<Vec<String>>=const{RefCell::new(Vec::new())};
    static ROOT_SEARCH_ROWS:RefCell<Vec<String>>=const{RefCell::new(Vec::new())};
    static ACTIVE_SCAN:RefCell<Option<(bool,String)>>=const{RefCell::new(None)};
}
pub(crate) fn scan_context()->Option<(bool,String)>{ACTIVE_SCAN.with(|cell|cell.borrow().clone())}
// Invoked only at the validated page's actual point-search call site.
pub(crate) fn observe_tagged_page(target:&[u8],page:&[u8])->Result<(),crate::leaf_read::LeafFault>{
    ACTIVE_ROUTE.with(|cell|{
        if let Some(route)=cell.borrow_mut().as_mut(){
            if route.key.as_slice()!=target||route.digest.is_some(){return Err(crate::leaf_read::LeafFault::GeneratedKey);}
            if route.boundary!=0{route.digest=Some(format!("{:x}",Sha256::digest(page)));}
        }
        Ok(())
    })
}
pub(crate) fn observe_root_search(target:&[u8],event:String)->Result<(),crate::root_read::RootFault>{
    ACTIVE_ROUTE.with(|cell|{
        let mut active=cell.borrow_mut();
        if let Some(route)=active.as_mut(){
            if route.key.as_slice()!=target||route.root.is_some(){return Err(crate::root_read::RootFault::Corrupt);}
            route.root=Some(event);
        }
        Ok(())
    })
}
fn point_call<T>(tag:&RouteTag,verify:bool,method:&'static str,f:impl FnOnce()->Result<T,ReaderError>)->Result<T,String>{
    ACTIVE_ROUTE.with(|cell|{
        let mut a=cell.borrow_mut();
        if a.is_some(){return Err("nested private route tag".to_owned());}
        *a=Some(ActiveRoute{verify,method,boundary:tag.boundary,kind:tag.kind.clone(),key:tag.key.clone(),digest:None,root:None});
        Ok(())
    })?;
    let result=f();
    let event=ACTIVE_ROUTE.with(|cell|cell.borrow_mut().take()).ok_or("missing active private route")?;
    let value=result.map_err(reader_error)?;
    let root=event.root.ok_or("missing actual generated root search")?;
    ROOT_SEARCH_ROWS.with(|rows|rows.borrow_mut().push(format!("root-search\t{}\t{}\t{}\t{}\t{}\t{}",event.verify,event.method,event.boundary,event.kind,bytes_hex(&event.key),root)));
    if event.boundary!=0{
        let digest=event.digest.ok_or("missing actual generated page route")?;
        ROUTE_ROWS.with(|rows|rows.borrow_mut().push(format!("route\t{}\t{}\t{}\t{}\t{}\t{}",event.verify,event.method,event.boundary,event.kind,bytes_hex(&event.key),digest)));
    }else if event.digest.is_some(){return Err("unexpected base tagged leaf route".into());}
    Ok(value)
}
fn write_route_ledger()->io::Result<()>{
    let path=env::var_os("RG_ROOT_ROUTE_LEDGER");
    let rootpath=env::var_os("RG_ROOT_SEARCH_LEDGER");
    ROOT_SEARCH_ROWS.with(|rows|{
        let rows=rows.borrow();
        let Some(path)=rootpath else{
            return if rows.is_empty(){Ok(())}else{Err(io::Error::new(io::ErrorKind::InvalidInput,"missing root search ledger"))};
        };
        if rows.is_empty(){return Err(io::Error::new(io::ErrorKind::InvalidData,"empty expected root search ledger"));}
        let mut out=fs::OpenOptions::new().write(true).create_new(true).open(path)?;
        writeln!(out,"RG_GENERATED_POINT_ROOT_SEARCH_V1")?;
        for row in rows.iter(){writeln!(out,"{row}")?;}
        out.flush()
    })?;
    if ACTIVE_ROUTE.with(|cell|cell.borrow().is_some()){return Err(io::Error::new(io::ErrorKind::InvalidData,"active private route at end"));}
    ROUTE_ROWS.with(|rows|{
        let rows=rows.borrow();
        let Some(path)=path else{
            return if rows.is_empty(){Ok(())}else{Err(io::Error::new(io::ErrorKind::InvalidInput,"missing route ledger"))};
        };
        if rows.len()!=36{return Err(io::Error::new(io::ErrorKind::InvalidData,"different private route count"));}
        let mut out=fs::OpenOptions::new().write(true).create_new(true).open(path)?;
        writeln!(out,"RG_ROOT_TAGGED_ROUTE_V1")?;
        for row in rows.iter(){writeln!(out,"{row}")?;}
        out.flush()
    })
}
fn read_tags(path:&std::ffi::OsStr)->Result<Vec<RouteTag>,String>{
    let raw=fs::read_to_string(path).map_err(reader_error)?;
    if !raw.ends_with('\n'){return Err("incomplete tagged key roster".into());}
    let mut keys=std::collections::BTreeSet::new();let mut tags=Vec::new();
    for (i,line) in raw.lines().enumerate(){
        let fields:Vec<_>=line.split('\t').collect();
        if fields.len()!=3||i>=9{return Err("different tagged key roster".into());}
        let boundary:usize=fields[0].parse().map_err(|_|"invalid tag boundary")?;
        let kind=["left","tie","right"][i%3];
        let key=parse_hex(fields[2])?;
        if boundary!=i/3+1||fields[1]!=kind||key.len()<128||!keys.insert(key.clone()){return Err("different tagged key order".into());}
        tags.push(RouteTag{boundary,kind:kind.into(),key});
    }
    if tags.len()!=9{return Err("different tagged key count".into());}
    Ok(tags)
}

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
    ACTIVE_SCAN.with(|cell|{let mut s=cell.borrow_mut();if s.is_some(){return Err("nested private scan".to_owned());}*s=Some((verify,tag.to_owned()));Ok(())})?;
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
    let context=ACTIVE_SCAN.with(|cell|cell.borrow_mut().take());
    if context!=Some((verify,tag.to_owned())){return Err("different private scan context".into());}
    if clean&&closed{Ok(())}else{Err("reader iterator error".into())}
}

fn observe(dir:&Path,queries:&[Vec<u8>],tags:&[RouteTag],verify:bool,out:&mut impl Write)->Result<(),String>{
    let mut db=Reader::open(dir,OpenOptions{verify_checksums:verify,..OpenOptions::default()}).map_err(reader_error)?;
    writeln!(out,"reader_open {verify} true").map_err(reader_error)?;
    for k in queries{
        let base=RouteTag{boundary:0,kind:"base".into(),key:k.to_vec()};
        let v=point_call(&base,verify,"get",||db.get(k))?;let has=point_call(&base,verify,"has",||db.has(k))?;
        if has!=v.is_some(){return Err("Get/Has presence mismatch".into());}
        writeln!(out,"point {verify} {} {} {} {}",bytes_hex(k),bytes_hex(v.as_deref().unwrap_or(&[])),v.is_none(),has).map_err(reader_error)?;
    }
    for tag in tags{
        let v=point_call(tag,verify,"get",||db.get(&tag.key))?;
        let has=point_call(tag,verify,"has",||db.has(&tag.key))?;
        if has!=v.is_some(){return Err("tagged Get/Has presence mismatch".into());}
        writeln!(out,"tagged_get {verify} {} {} {} {} {}",tag.boundary,tag.kind,bytes_hex(&tag.key),bytes_hex(v.as_deref().unwrap_or(&[])),v.is_none()).map_err(reader_error)?;
        writeln!(out,"tagged_has {verify} {} {} {} {has}",tag.boundary,tag.kind,bytes_hex(&tag.key)).map_err(reader_error)?;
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
    if args.len()!=4{return Err("expected private native database root and exact key-only and tagged query rosters".into());}
    let tags=read_tags(&args[3])?;
    let keys=fs::read_to_string(&args[2]).map_err(reader_error)?;
    if !keys.ends_with('\n'){return Err("key-only query roster incomplete".into());}
    let queries:Vec<_>=keys.lines().map(parse_hex).collect::<Result<_,_>>()?;
    if queries.is_empty()||queries.windows(2).any(|p|p[0]>=p[1])||!queries[0].is_empty()||queries.iter().filter(|x|x.len()==204).count()<381{
        return Err("different sorted unique long query roster".into());
    }
    let mut out=io::BufWriter::new(io::stderr().lock());
    observe(Path::new(&args[1]),&queries,&tags,true,&mut out)?;
    observe(Path::new(&args[1]),&queries,&tags,false,&mut out)?;
    writeln!(out,"reader_done true").map_err(reader_error)?;
    out.flush().map_err(reader_error)
}
pub(crate) fn run_reader()->ExitCode{
    match run(){
        Ok(())=>match crate::generated_keyflags::write_ledger().and_then(|_|crate::generated_root::write_root_ledger()).and_then(|_|write_route_ledger()).and_then(|_|crate::generated_combined::write_scan_ledger()){
            Ok(())=>ExitCode::SUCCESS,
            Err(e)=>{eprintln!("private generated leaf/root ledger: {e}");ExitCode::FAILURE},
        },
        Err(e)=>{eprintln!("{e}");ExitCode::FAILURE}
    }
}
