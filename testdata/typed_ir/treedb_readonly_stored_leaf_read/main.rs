mod go_memory;
mod go_native_local_inventory;
mod codec;
mod vlog_read;
mod leaf_read;
use crate::go_native_local_inventory::{LocalInventoryHandle,LocalDirectory,with_local_inventory_ref,new_local_inventory,
    LocalInventoryFault,LocalInventoryReadFault};
use crate::vlog_read::{ReadPtr,ReadFault,read_owned};
use crate::leaf_read::{LeafValue,decode_leaf};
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
    if args.len()!=3{return Err("expected frozen input root and record-derived leaf pointer TSV".into());}
    let owner=new_local_inventory::<bool>();let alias=owner.clone();let root=Path::new(&args[1]);
    register(&owner,root,"value_vlog",b"value-l0-000001.log",VALUE_ID,false)?;
    register(&owner,root,"leaf_vlog",b"value-l255-000001.log",LEAF_ID,true)?;
    let input=fs::read_to_string(&args[2]).map_err(|e|e.to_string())?;let mut lines=input.lines();
    if lines.next()!=Some("ORIGINAL597_RECORD_DERIVED_LEAF_PTRS_V1\t4"){return Err("different exact leaf pointer input schema".into());}
    let mut pointers=Vec::new();
    for row in lines{
        let f:Vec<_>=row.split('\t').collect();if f.len()!=3{return Err("different leaf pointer row grammar".into());}
        let start=f[0].parse::<u64>().map_err(|_|"bad leaf start")?;
        let file_id=f[1].parse::<u32>().map_err(|_|"bad leaf file id")?;
        let length=f[2].parse::<u32>().map_err(|_|"bad leaf length hint")?;
        if file_id!=LEAF_ID{return Err("different actual leaf-log file id".into());}
        let offset=start.checked_add(4).ok_or("leaf pointer overflow")?;
        pointers.push((start,ReadPtr{offset,length,file_id}));
    }
    if pointers.len()!=4{return Err("different exact record-derived leaf pointer count".into());}
    let stdout=io::stdout();let mut out=io::BufWriter::new(stdout.lock());
    let mut rows=0usize;let mut values=0usize;let mut tombstones=0usize;
    for verify in [true,false]{
        for &(start,leaf_ptr) in &pointers {
            let page=read_owned(&alias,leaf_ptr,verify,MAX as i64,i64::MAX as u64,MAX,MAX)
                .map_err(|err|format!("leaf/{verify}/{start}: {err:?}"))?;
            let (header,entries)=decode_leaf(&page,verify,4096).map_err(|err|format!("leaf-view/{verify}/{start}: {err:?}"))?;
            for (index,row) in entries.iter().enumerate(){
                write!(out,"{}\t{start}\t{}\t{}\t{}\t{}\t{index}\t{}\t{}\t",u8::from(verify),
                    header.page_id,header.flags,header.count,header.checksum,row.flags,row.revision).map_err(|e|e.to_string())?;
                hex(&mut out,&row.key).map_err(|e|e.to_string())?;
                let owned;
                let bytes=match row.value {
                    LeafValue::Inline(v)=>{write!(out,"\tinline\t-\t-\t-\t").map_err(|e|e.to_string())?;v},
                    LeafValue::Pointer(ptr)=>{
                        write!(out,"\tptr\t{}\t{}\t{}\t",ptr.offset,ptr.length,ptr.file_id).map_err(|e|e.to_string())?;
                        owned=read_owned(&alias,ptr,verify,MAX as i64,i64::MAX as u64,MAX,MAX)
                            .map_err(|err|format!("stored-value/{verify}/{start}/{index}: {err:?}"))?;
                        values+=1;owned.as_slice()
                    },
                    LeafValue::Tombstone=>{write!(out,"\ttombstone\t-\t-\t-\t").map_err(|e|e.to_string())?;tombstones+=1;&[][..]}
                };
                hex(&mut out,bytes).map_err(|e|e.to_string())?;writeln!(out).map_err(|e|e.to_string())?;
                rows+=1;
            }
        }
    }
    out.flush().map_err(|e|e.to_string())?;
    with_local_inventory_ref(&owner,|r|r.retire()).map_err(|e|format!("{e:?}"))?;
    if !matches!(read_owned(&alias,pointers[0].1,true,MAX as i64,i64::MAX as u64,MAX,MAX),
        Err(ReadFault::Host(LocalInventoryReadFault::Owner(LocalInventoryFault::Closed)))) {
        return Err("closed actual shared owner remained readable".into());
    }
    eprintln!("physical leaf rows {rows} stored value pointer reads {values} tombstones {tombstones}");
    Ok(())
}
fn main()->ExitCode{match run(){Ok(())=>ExitCode::SUCCESS,Err(e)=>{eprintln!("{e}");ExitCode::FAILURE}}}
