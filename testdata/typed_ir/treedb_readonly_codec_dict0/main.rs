mod codec;
use std::{env,fs,io::{self,Write},process::ExitCode};
use codec::{decompress_dict0_frame,DecodedFrame};
fn unhex(s:&str)->Result<Vec<u8>,String>{
    let b=s.as_bytes();
    if b.len()%2!=0{return Err("odd hex".into());}
    let digit=|x:u8|match x{b'0'..=b'9'=>Some(x-b'0'),b'a'..=b'f'=>Some(x-b'a'+10),_=>None};
    b.chunks_exact(2).map(|p|digit(p[0]).zip(digit(p[1])).map(|(a,b)|a*16+b).ok_or("nonhex".into())).collect()
}
fn write_hex(mut out:impl Write, b:&[u8])->io::Result<()>{
    const HEX:&[u8;16]=b"0123456789abcdef";
    for &x in b {out.write_all(&[HEX[(x>>4)as usize],HEX[(x&15)as usize]])?;} Ok(())
}
fn go()->Result<(),String>{
    let path=env::args().nth(1).ok_or("missing record input")?;
    if env::args().len()!=2{return Err("expected exactly one input path".into());}
    let raw=fs::read_to_string(path).map_err(|e|e.to_string())?;
    let mut lines=raw.lines();
    if lines.next()!=Some("TREEDB_DICT0_CODEC_INPUT_V1\t304"){return Err("bad input schema".into());}
    let stdout=io::stdout();let mut out=io::BufWriter::new(stdout.lock());
    let mut n=0usize;
    for line in lines{
        let rows:Vec<_>=line.split('\t').collect();
        if rows.len()!=6{return Err("bad record".into());}
        let kind=rows[0];
        if kind!="value"&&kind!="leaf"{return Err("bad record kind".into());}
        let offset=rows[1].parse::<u64>().map_err(|_|"bad offset")?;
        let tag=rows[2].parse::<u8>().map_err(|_|"bad tag")?;
        let dict=rows[3].parse::<u64>().map_err(|_|"bad dict")?;
        let raw_len=rows[4].parse::<u32>().map_err(|_|"bad raw len")?;
        let payload=unhex(rows[5])?;
        let bytes=match decompress_dict0_frame(tag,dict,&payload,raw_len,64*1024*1024,i64::MAX as u64)
            .map_err(|e|format!("{kind}/{offset}: {e:?}"))?{
                DecodedFrame::Bytes(v)=>v,
                DecodedFrame::Nil=>return Err(format!("{kind}/{offset}: unexpected nil"))
            };
        if bytes.len()!=raw_len as usize{return Err("bad decoded len".into());}
        write!(out,"{kind}\t{offset}\t{tag}\t{raw_len}\t").map_err(|e|e.to_string())?;
        write_hex(&mut out,&bytes).map_err(|e|e.to_string())?;
        writeln!(out).map_err(|e|e.to_string())?;
        n+=1;
    }
    if n!=304{return Err(format!("expected 304 actual records, got {n}"));}
    out.flush().map_err(|e|e.to_string())?;
    Ok(())
}
fn main()->ExitCode{
    match go(){Ok(())=>ExitCode::SUCCESS,Err(e)=>{eprintln!("{e}");ExitCode::FAILURE}}
}
