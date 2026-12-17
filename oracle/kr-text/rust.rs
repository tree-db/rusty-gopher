use go2rust_output::{
    go_io::Writer,
    go_slice::Slice,
    go_std::{join_bytes,replace_bytes, split_bytes,trim_space_bytes},
    go_string::Str,
    p_162fe48a1ae7ee36 as text,
};
use std::{cell::RefCell, env, fs, rc::Rc};

fn hex(b: &[u8]) -> String {
    b.iter().map(|v| format!("{v:02x}")).collect()
}
fn info(b: &Slice<u8>) -> String {
    format!("{}:{}:{}:{}",b.is_nil(),b.len(),b.cap(),
        hex(&b.view(None,Some(b.cap() as usize),None).to_vec()))
}
fn rows(b: &Slice<Slice<u8>>) -> String {
    format!("{}:{}:{}:{}",b.is_nil(),b.len(),b.cap(),
        b.to_vec().iter().map(info).collect::<Vec<_>>().join("/"))
}
fn pages(b: &Slice<Slice<Slice<u8>>>) -> String {
    format!("{}:{}:{}:{}",b.is_nil(),b.len(),b.cap(),
        b.to_vec().iter().map(rows).collect::<Vec<_>>().join("|"))
}
fn decode(x: &str) -> Slice<u8> {
    if x=="-" {return Slice::default();}
    Slice::literal(x.as_bytes().chunks_exact(2).map(|pair|
        u8::from_str_radix(std::str::from_utf8(pair).unwrap(),16).unwrap()).collect())
}
#[derive(Default)]
struct Sink {
    next: usize,
    out: Vec<u8>,
    events: Vec<String>,
}
fn main() {
    let path = env::args().nth(1).unwrap();
    for (id,line) in fs::read_to_string(path).unwrap().lines().enumerate() {
        let args:Vec<_> = line.split(' ').collect();
        let (raw,prefix,sep,limit) = (decode(args[0]),decode(args[1]),decode(args[2]),args[3].parse().unwrap());
        let b = if raw.is_nil() { Slice::default() } else {
            let len=raw.len() as usize;
            let b=Slice::make(len,Some(len+7));
            b.copy_from(raw.clone());
            let extended=b.view(None,Some(len+7),None);
            for i in len..(len+7) {extended.set(i,(i ^ 0x5a) as u8);}
            b
        };
        println!("{id} indent {} {}", hex(text::g_Indent(Str::new(&b.to_vec()),Str::new(&prefix.to_vec())).bytes()),info(&text::g_IndentBytes(b.clone(),prefix.clone())));
        println!("{id} wrap {} {}", hex(text::g_Wrap(Str::new(&b.to_vec()),limit).bytes()),info(&text::g_WrapBytes(b.clone(),limit)));
        let parts=split_bytes(b.clone(),sep.clone());
        let trim=trim_space_bytes(b.clone());
        let joint=join_bytes(parts.clone(),sep.clone());
        let rep=replace_bytes(b.clone(),sep.clone(),prefix.clone(),(id%7) as i64-2);
        let words=text::g_WrapWords(parts.clone(),1,limit,100_000);
        println!("{id} adapters {} {} {} {}", rows(&parts),info(&trim),info(&joint),info(&rep));
        println!("{id} grouped {}",pages(&words));
        if b.len()>0 {
            let i=b.len() as usize /2;
            b.set(i,b.get(i)^0xa5);
        }
        println!("{id} alias {} {} {} {} {}",rows(&parts),info(&trim),info(&joint),info(&rep),pages(&words));

        let pre=Slice::literal(vec![prefix.clone(),Slice::literal(vec![0x56,0x20]),Slice::literal(vec![0x23,0x23])]);
        for fail_at in [0usize,1,2,5] {
            let out=Rc::new(RefCell::new(Sink::default()));
            let owned=out.clone();
            let fault=Rc::new(Str::new(b"first short write"));
            let owned_fault=fault.clone();
            let w=text::g_NewIndentWriter(Writer::from_fn(move |b| {
                let mut data=owned.borrow_mut();
                data.next+=1;
                data.events.push(info(&b));
                let mut n=b.len() as usize;
                if data.next==fail_at {
                    n/=2;
                    data.out.extend_from_slice(&b.to_vec()[..n]);
                    return (n as i64,Some(owned_fault.clone()));
                }
                data.out.extend_from_slice(&b.to_vec());
                (n as i64,None)
            }),pre.clone());
            pre.set(1,Slice::literal(vec![b'a'+fail_at as u8,b'#']));
            let k=raw.len() as usize /2;
            let is_fault=|e:&Option<Rc<Str>>|e.as_ref().is_some_and(|v|Rc::ptr_eq(v,&fault));
            for chunk in [raw.view(None,Some(k),None),raw.view(Some(k),None,None)] {
                let (n,e)=w.write(chunk.clone());
                print!("{id} write {n}:{}",is_fault(&e));
                if e.is_some() {
                    let (n,e)=w.write(chunk.view(Some(n as usize),None,None));
                    print!(":{n}:{}",is_fault(&e));
                }
                println!();
            }
            let out=out.borrow();
            println!("{id} stream {} {}",out.events.join(","),hex(&out.out));
        }
    }
}
