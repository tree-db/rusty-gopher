// The selected ordinary regexp provider uses the pinned Rust native
// engine with actual checked Go-normalized pattern descriptors. Raw
// Go input/replacement byte strings and capture offsets stay raw.
use regex::{Regex,RegexBuilder};
use std::rc::Rc;

fn decode_one(b:&[u8])->(char,usize){
 if b.is_empty(){return ('\u{FFFD}',0)}
 for n in 1..=4.min(b.len()){if let Ok(s)=std::str::from_utf8(&b[..n]){let mut it=s.chars();if let Some(c)=it.next(){if it.next().is_none(){return(c,n)}}}}
 ('\u{FFFD}',1)
}
struct Normalized{text:String,boundary:Vec<(usize,usize)>}
impl Normalized{
 fn new(raw:&[u8])->Self{let mut text=String::new();let mut boundary=vec![(0,0)];let mut p=0;while p<raw.len(){let(c,w)=decode_one(&raw[p..]);text.push(c);p+=w;boundary.push((p,text.len()));}Self{text,boundary}}
 fn norm(&self,raw:usize)->usize{self.boundary[self.boundary.binary_search_by_key(&raw,|x|x.0).expect("raw boundary")].1}
 fn raw(&self,norm:usize)->usize{self.boundary[self.boundary.binary_search_by_key(&norm,|x|x.1).expect("normalized boundary")].0}
}
type Capture=Option<(usize,usize)>;
fn captures(re:&Regex,n:&Normalized,pos:usize)->Option<Vec<Capture>>{
 re.captures_at(&n.text,n.norm(pos)).map(|m|(0..m.len()).map(|i|m.get(i).map(|c|(n.raw(c.start()),n.raw(c.end())))).collect())
}
fn is_member(c:char,ranges:&[(u32,u32)])->bool{let v=c as u32;let i=ranges.partition_point(|&(_,end)|end<v);i<ranges.len()&&ranges[i].0<=v}
fn extract<'a>(t:&'a[u8],ranges:&[(u32,u32)])->Option<(&'a[u8],Option<usize>,usize)>{
 if t.is_empty(){return None}let brace=t[0]==b'{';let start=if brace{1}else{0};let mut i=start;
 while i<t.len(){let(c,w)=decode_one(&t[i..]);if !is_member(c,ranges){break}i+=w}
 if i==start{return None}let name=&t[start..i];if brace{if i>=t.len()||t[i]!=b'}'{return None}i+=1}
 let mut num=Some(0usize);for &d in name{let Some(x)=num else{break};if !d.is_ascii_digit()||x>=100_000_000{num=None;break}num=Some(x*10+usize::from(d-b'0'))}
 if name.len()>1&&name[0]==b'0'{num=None}Some((name,num,i))
}
fn expand(dst:&mut Vec<u8>,raw:&[u8],mut t:&[u8],cap:&[Capture],names:&[Vec<u8>],ranges:&[(u32,u32)]){
 while let Some(i)=t.iter().position(|&b|b==b'$'){
  dst.extend_from_slice(&t[..i]);t=&t[i+1..];
  if t.first()==Some(&b'$'){dst.push(b'$');t=&t[1..];continue}
  let Some((name,num,used))=extract(t,ranges) else{dst.push(b'$');continue};t=&t[used..];
  if let Some(n)=num{if let Some(Some((a,b)))=cap.get(n){dst.extend_from_slice(&raw[*a..*b]);}}
  else{for (i,n) in names.iter().enumerate(){if n.as_slice()==name{if let Some(Some((a,b)))=cap.get(i){dst.extend_from_slice(&raw[*a..*b]);break}}}}
 }
 dst.extend_from_slice(t)
}
fn replace(re:&Regex,n:&Normalized,raw:&[u8],t:&[u8],names:&[Vec<u8>],ranges:&[(u32,u32)])->Vec<u8>{
 let mut last=0;let mut pos=0;let mut out=Vec::new();
 while pos<=raw.len(){
  let Some(cap)=captures(re,n,pos) else{break};let(a,b)=cap[0].unwrap();out.extend_from_slice(&raw[last..a]);
  if b>last||a==0{expand(&mut out,raw,t,&cap,names,ranges)}last=b;
  let(_,width)=decode_one(&raw[pos..]);if pos+width>b{pos+=width}else if pos+1>b{pos+=1}else{pos=b}
 }
 out.extend_from_slice(&raw[last..]);out
}

#[derive(Clone,Copy)]
pub(crate) struct Descriptor {
    pub raw: &'static [u8],
    pub pattern: &'static str,
    pub names: &'static [&'static [u8]],
}
struct Compiled {
    regex: Regex,
    names: Vec<Vec<u8>>,
}
#[derive(Clone,Default)]
pub(crate) struct Handle(Option<Rc<Compiled>>);

impl Handle {
    pub(crate) fn must_compile(raw: &[u8], rows: &[Descriptor]) -> Self {
        SPECIAL_BYTES.with(|s| assert!(s.get().is_some(), "missing checked regexp initialization"));
        let mut found = rows.iter().filter(|d| d.raw == raw);
        let descriptor = found.next().expect("checked regexp pattern origin lost");
        assert!(found.next().is_none(), "duplicate checked regexp pattern descriptor");
        // The checked Go normalizer bounds nesting and expanded syntax.
        // Native engine private resource defaults must not narrow it.
        let regex = RegexBuilder::new(descriptor.pattern)
            .nest_limit(192)
            .size_limit(64 * 1024 * 1024)
            .build().expect("checked regexp descriptor cannot compile");
        assert_eq!(regex.captures_len(), descriptor.names.len(), "checked regexp capture census changed");
        Self(Some(Rc::new(Compiled{
            regex,
            names: descriptor.names.iter().map(|n| n.to_vec()).collect(),
        })))
    }
    fn compiled(&self) -> &Compiled {
        self.0.as_deref().expect("unproved nil regexp handle")
    }
    pub(crate) fn match_string(&self, raw: &[u8]) -> bool {
        let n=Normalized::new(raw);
        self.compiled().regex.is_match(&n.text)
    }
    pub(crate) fn find_string_submatch_index(&self, raw: &[u8]) -> crate::go_memory::Slice<i64> {
        let n=Normalized::new(raw);
        let Some(caps)=captures(&self.compiled().regex,&n,0) else { return crate::go_memory::Slice::default() };
        let mut out=Vec::with_capacity(caps.len()*2);
        for cap in caps {
            if let Some((a,b))=cap {
                out.push(i64::try_from(a).expect("Go int capture start"));
                out.push(i64::try_from(b).expect("Go int capture end"));
            } else { out.push(-1); out.push(-1); }
        }
        // The source descriptor admits only complete 2*(1+nsub) capture
        // programs, nsub<=15, and the pinned Go noscan int growth
        // size class for initial cap0 exactly equals this length.
        crate::go_memory::Slice::literal(out)
    }
    pub(crate) fn replace_all_string(&self,raw:&[u8],replacement:&[u8],ranges:&[(u32,u32)])->Vec<u8>{
        let n=Normalized::new(raw); let c=self.compiled();
        replace(&c.regex,&n,raw,replacement,&c.names,ranges)
    }
}

// Actual pinned regexp.go initializes a private ASCII QuoteMeta bitmap.
// Preserve its real package-init action even though no QuoteMeta method
// grants authority in this bounded provider. Native matching owns its
// own engine allocation rather than the private Go match pools.
thread_local!{
    static SPECIAL_BYTES: std::cell::OnceCell<[u8;16]> = const { std::cell::OnceCell::new() };
}
pub(crate) fn initialize(){
    let mut bytes=[0u8;16];
    for b in b"\\.+*?()|[]{}^$" {
        bytes[usize::from(*b)%16] |= 1u8 << (*b/16);
    }
    SPECIAL_BYTES.with(|s| assert!(s.set(bytes).is_ok(),"duplicate checked regexp initialization"));
}
