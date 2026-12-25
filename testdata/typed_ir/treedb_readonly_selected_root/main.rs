mod go_memory;
mod go_native_local_inventory;
mod codec;
mod vlog_read;
mod leaf_read;
mod root_read;
use crate::go_native_local_inventory::{LocalInventoryHandle,LocalDirectory,with_local_inventory_ref,new_local_inventory,
    LocalInventoryFault,LocalInventoryReadFault};
use crate::vlog_read::{ReadPtr,ReadFault,read_owned};
use crate::leaf_read::{LeafValue,decode_leaf};
use crate::root_read::{PriorClosure,select_rejoined,decode_children};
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
    if args.len()!=3{return Err("expected frozen input root and authenticated prior closure scalar TSV".into());}
    let owner=new_local_inventory::<bool>();let alias=owner.clone();let root=Path::new(&args[1]);
    register(&owner,root,"value_vlog",b"value-l0-000001.log",VALUE_ID,false)?;
    register(&owner,root,"leaf_vlog",b"value-l255-000001.log",LEAF_ID,true)?;
    let index=fs::read(root.join("index.db")).map_err(|e|e.to_string())?;
    if index.len()!=262144{return Err("different authenticated frozen index extent".into());}
    let input=fs::read_to_string(&args[2]).map_err(|e|e.to_string())?;
    let mut lines=input.lines();
    if lines.next()!=Some("ORIGINAL597_PRIOR_V1_CLOSURE_V1\t2"){return Err("different closure receipt schema".into());}
    let mut prior=Vec::new();
    for row in lines{
        let f:Vec<_>=row.split('\t').map(|x|x.parse::<u64>()).collect::<Result<_,_>>().map_err(|_|"bad closure row")?;
        if f.len()!=8{return Err("different prior closure row extent".into());}
        prior.push(PriorClosure{slot:f[0],seq:f[1],record:f[2],manifest:f[3],bytes:f[4],
            entries:u32::try_from(f[5]).map_err(|_|"bad entry count")?,pages:u32::try_from(f[6]).map_err(|_|"bad page count")?,total:f[7]});
    }
    let selected=select_rejoined(&index,&prior).map_err(|e|format!("selected root: {e:?}"))?;
    let children=decode_children(&index,selected,4096).map_err(|e|format!("stored root children: {e:?}"))?;
    let stdout=io::stdout();let mut out=io::BufWriter::new(stdout.lock());
    writeln!(out,"root\t{}\t{}\t{}\t{}\t{}\t{}\t{}\t{}",selected.proof.slot,selected.proof.seq,
        selected.proof.record,selected.user,selected.system,selected.proof.total,selected.proof.manifest,selected.store).map_err(|e|e.to_string())?;
    for child in &children{
        write!(out,"child\t{}\t{}\t{}\t{}\t{}\t",child.pointer.file_id,child.pointer.offset,child.raw_hint,child.sub_index,child.pointer.length).map_err(|e|e.to_string())?;
        hex(&mut out,&child.key).map_err(|e|e.to_string())?;writeln!(out).map_err(|e|e.to_string())?;
    }
    let mut rows=0usize;let mut values=0usize;let mut leaves=0usize;
    for verify in [true,false]{
        for reverse in [false,true]{
            let mut previous:Option<Vec<u8>>=None;
            for ix in 0..children.len(){
                let i=if reverse{children.len()-1-ix}else{ix};let child=&children[i];
                let page=read_owned(&alias,child.pointer,verify,MAX as i64,i64::MAX as u64,MAX,MAX)
                    .map_err(|err|format!("stored leaf {i}/{verify}: {err:?}"))?;
                leaves+=1;
                let (_,entries)=decode_leaf(&page,verify,4096).map_err(|err|format!("leaf view {i}/{verify}: {err:?}"))?;
                if entries.is_empty(){return Err("unexpected empty leaf".into());}
                if entries[0].key<child.key||children.get(i+1).is_some_and(|n|entries.last().unwrap().key>=n.key){
                    return Err("actual separator does not bound leaf".into());
                }
                for j in 0..entries.len(){
                    let row=&entries[if reverse{entries.len()-1-j}else{j}];
                    if previous.as_ref().is_some_and(|p|if reverse{p<=&row.key}else{p>=&row.key}){
                        return Err("actual traversal key order invalid".into());
                    }
                    previous=Some(row.key.clone());
                    let owned;
                    let bytes=match row.value {
                        LeafValue::Inline(v)=>v,
                        LeafValue::Pointer(ptr)=>{
                            owned=read_owned(&alias,ptr,verify,MAX as i64,i64::MAX as u64,MAX,MAX)
                                .map_err(|err|format!("stored value {i}/{j}/{verify}: {err:?}"))?;
                            values+=1;owned.as_slice()
                        },
                        LeafValue::Tombstone=>continue,
                    };
                    write!(out,"scan\t{}\t{}\t",u8::from(verify),u8::from(reverse)).map_err(|e|e.to_string())?;
                    hex(&mut out,&row.key).map_err(|e|e.to_string())?;write!(out,"\t").map_err(|e|e.to_string())?;
                    hex(&mut out,bytes).map_err(|e|e.to_string())?;writeln!(out).map_err(|e|e.to_string())?;
                    rows+=1;
                }
            }
        }
    }
    out.flush().map_err(|e|e.to_string())?;
    with_local_inventory_ref(&owner,|r|r.retire()).map_err(|e|format!("{e:?}"))?;
    if !matches!(read_owned(&alias,children[0].pointer,true,MAX as i64,i64::MAX as u64,MAX,MAX),
        Err(ReadFault::Host(LocalInventoryReadFault::Owner(LocalInventoryFault::Closed)))) {
        return Err("closed actual shared owner remained readable".into());
    }
    eprintln!("root selected scans {rows} stored leaf reads {leaves} stored value reads {values}");
    Ok(())
}
fn main()->ExitCode{match run(){Ok(())=>ExitCode::SUCCESS,Err(e)=>{eprintln!("{e}");ExitCode::FAILURE}}}
