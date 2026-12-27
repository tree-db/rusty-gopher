mod go_memory;
mod go_native_local_inventory;
mod codec;
mod vlog_read;
use crate::go_native_local_inventory::{LocalInventoryHandle,LocalDirectory,with_local_inventory_ref,new_local_inventory,
    LocalInventoryFault,LocalInventoryReadFault};
use crate::vlog_read::{ReadPtr,ReadFault,read_owned};
use std::{env,fs,io::{self,Write},os::unix::ffi::OsStrExt,path::Path,process::ExitCode};

const VALUE_ID:u32=0x8000_0001;
const LEAF_ID:u32=0xff80_0001;
const MAX:usize=64*1024*1024;

fn register(owner:&LocalInventoryHandle<bool>,root:&Path,sub:&str,name:&[u8],id:u32,compact:bool)->Result<(),String>{
    let directory=LocalDirectory::from_canonical_path(root.join(sub).as_os_str().as_bytes().to_vec())
        .map_err(|e|format!("{e:?}"))?;
    let entries=directory.list_complete().map_err(|e|format!("{e:?}"))?;
    if entries.len()!=1{return Err("different actual frozen segment directory roster".into());}
    let entry=entries.into_iter().next().unwrap().classify().map_err(|e|format!("{e:?}"))?;
    if entry.raw_name()!=name{return Err("different actual frozen segment filename".into());}
    let file=entry.open_regular().map_err(|e|format!("{e:?}"))?;
    with_local_inventory_ref(owner,|r|r.insert(id,file,compact)).map_err(|e|format!("{e:?}"))
}
fn hex(mut out:impl Write,b:&[u8])->io::Result<()>{
    const TABLE:&[u8;16]=b"0123456789abcdef";
    for &x in b {out.write_all(&[TABLE[(x>>4)as usize],TABLE[(x&15)as usize]])?;}Ok(())
}
fn run()->Result<(),String>{
    let args:Vec<_>=env::args_os().collect();
    if args.len()!=3{return Err("expected frozen input root and record-derived pointer TSV".into());}
    let owner=new_local_inventory::<bool>();let alias=owner.clone();let root=Path::new(&args[1]);
    register(&owner,root,"value_vlog",b"value-l0-000001.log",VALUE_ID,false)?;
    register(&owner,root,"leaf_vlog",b"value-l255-000001.log",LEAF_ID,true)?;
    let input=fs::read_to_string(&args[2]).map_err(|e|e.to_string())?;
    let mut lines=input.lines();
    if lines.next()!=Some("ORIGINAL597_RECORD_DERIVED_POINTERS_V1\t304"){return Err("different exact pointer input schema".into());}
    let mut pointers=Vec::new();
    for row in lines{
        let f:Vec<_>=row.split('\t').collect();
        if f.len()!=4{return Err("different pointer row grammar".into());}
        let kind=f[0];let start=f[1].parse::<u64>().map_err(|_|"bad offset")?;
        let file_id=f[2].parse::<u32>().map_err(|_|"bad file id")?;
        let length=f[3].parse::<u32>().map_err(|_|"bad length hint")?;
        if (kind,file_id)!=("value",VALUE_ID)&&(kind,file_id)!=("leaf",LEAF_ID){return Err("different source-selected record kind/id".into());}
        let offset=start.checked_add(4).ok_or("pointer offset overflow")?;
        pointers.push((kind,start,ReadPtr{offset,length,file_id}));
    }
    if pointers.len()!=304{return Err("different exact record-derived pointer roster".into());}
    let stdout=io::stdout();let mut out=io::BufWriter::new(stdout.lock());
    for verify in [true,false] {
        for &(kind,start,ptr) in &pointers {
            let raw=read_owned(&alias,ptr,verify,MAX as i64,i64::MAX as u64,MAX,MAX)
                .map_err(|err|format!("{verify}/{kind}/{start}: {err:?}"))?;
            write!(out,"{}\t{kind}\t{start}\t",u8::from(verify)).map_err(|e|e.to_string())?;
            hex(&mut out,&raw).map_err(|e|e.to_string())?;
            writeln!(out).map_err(|e|e.to_string())?;
        }
    }
    out.flush().map_err(|e|e.to_string())?;
    with_local_inventory_ref(&owner,|r|r.retire()).map_err(|e|format!("{e:?}"))?;
    let ptr=pointers[0].2;
    if !matches!(read_owned(&alias,ptr,true,MAX as i64,i64::MAX as u64,MAX,MAX),
        Err(ReadFault::Host(LocalInventoryReadFault::Owner(LocalInventoryFault::Closed)))) {
        return Err("closed actual shared owner remained readable".into());
    }
    let generated_calls=rg_valuelog_strip_fragment::observed_calls();
    if generated_calls!=8{return Err(format!("different actual generated trailer strip calls: {generated_calls}"));}
    eprintln!("actual local VLog owned reads 608 records across checksum true/false; generated trailer strip calls {generated_calls}");
    Ok(())
}
fn main()->ExitCode{
    match run(){Ok(())=>ExitCode::SUCCESS,Err(e)=>{eprintln!("{e}");ExitCode::FAILURE}}
}
