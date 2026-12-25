mod go_memory;
mod go_native_local_inventory;
use go_native_local_inventory::{LocalDirectory, LocalInventoryHandle, LocalInventoryReadFault,
    LocalInventoryFault, new_local_inventory, with_local_inventory_ref};
use std::{env,io::{self,Write},os::unix::ffi::OsStrExt,path::Path,process::ExitCode};

fn registered(owner:&LocalInventoryHandle<bool>, root:&Path, sub:&str, expected:&[u8], key:u32, meta:bool)
    ->Result<u64,String>{
    let path=root.join(sub);
    let directory=LocalDirectory::from_canonical_path(path.as_os_str().as_bytes().to_vec()).map_err(|x|format!("{x:?}"))?;
    let entries=directory.list_complete().map_err(|x|format!("{x:?}"))?;
    if entries.len()!=1{return Err("unexpected selected input directory roster".into());}
    let entry=entries.into_iter().next().unwrap().classify().map_err(|x|format!("{x:?}"))?;
    if entry.raw_name()!=expected{return Err("different selected test fixture name".into());}
    let file=entry.open_regular().map_err(|x|format!("{x:?}"))?;
    let size=u64::try_from(file.captured_size()).map_err(|_|"invalid captured size")?;
    with_local_inventory_ref(owner, |resource|resource.insert(key,file,meta)).map_err(|x|format!("{x:?}"))?;
    Ok(size)
}
fn records(owner:&LocalInventoryHandle<bool>, key:u32, size:u64, expected_meta:bool, out:&mut impl Write)
    ->Result<usize,String>{
    let mut off=0u64;let mut count=0usize;
    while off<size {
        let (header,meta)=with_local_inventory_ref(owner, |r|r.read_exact_at(key,off,20,20))
            .map_err(|x|format!("{x:?}"))?.into_parts();
        if meta!=expected_meta||header.len()!=20{return Err("different actual owned row metadata/header".into());}
        let n=u32::from_le_bytes(header[16..20].try_into().map_err(|_|"record length")?) as usize;
        let body_start=off.checked_add(20).ok_or("header overflow")?;
        let end=body_start.checked_add(u64::try_from(n).map_err(|_|"length overflow")?).ok_or("body overflow")?;
        if n==0||end>size{return Err("different selected actual source record extent".into());}
        let (body,meta)=with_local_inventory_ref(owner, |r|r.read_exact_at(key,body_start,n,64*1024*1024-20))
            .map_err(|x|format!("{x:?}"))?.into_parts();
        if meta!=expected_meta||body.len()!=n{return Err("different actual owned row metadata/body".into());}
        out.write_all(&header).map_err(|x|x.to_string())?;
        out.write_all(&body).map_err(|x|x.to_string())?;
        off=end;count+=1;
    }
    if off!=size{return Err("different actual captured extent".into());}
    Ok(count)
}
fn run()->Result<(),String>{
    let mut args=env::args_os();let _=args.next();
    let root=args.next().ok_or("missing frozen log dir")?;
    if args.next().is_some(){return Err("unexpected argument".into());}
    let owner=new_local_inventory::<bool>();
    let alias=owner.clone();
    let root=Path::new(&root);
    let size_a=registered(&owner,root,"value_vlog",b"value-l0-000001.log",1,false)?;
    let size_b=registered(&owner,root,"leaf_vlog",b"value-l255-000001.log",2,true)?;
    let stdout=io::stdout();let mut out=io::BufWriter::new(stdout.lock());
    let a=records(&alias,1,size_a,false,&mut out)?;
    let b=records(&alias,2,size_b,true,&mut out)?;
    out.flush().map_err(|x|x.to_string())?;
    with_local_inventory_ref(&owner,|r|r.retire()).map_err(|x|format!("{x:?}"))?;
    if !matches!(with_local_inventory_ref(&alias,|r|r.read_exact_at(1,0,1,1)),
                 Err(LocalInventoryReadFault::Owner(LocalInventoryFault::Closed))) {
        return Err("closed actual shared owner still readable".into());
    }
    eprintln!("actual positional reads {} records {} bytes {}",2*(a+b),a+b,size_a+size_b);
    Ok(())
}
fn main()->ExitCode{
    match run(){Ok(())=>ExitCode::SUCCESS,Err(e)=>{eprintln!("{e}");ExitCode::FAILURE}}
}
