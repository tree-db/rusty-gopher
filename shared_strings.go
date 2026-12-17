package main

import "strings"

// useSharedStringStorage installs the opt-in immutable string representation
// needed by exact standard-library adapters that share or adopt owned bytes.
// The compiler calls it only when a selected adapter requires this ABI.
func (c *Compiler) useSharedStringStorage() {
	field := "src/go_string.rs"
	rt := string(c.files[field])
	const common = "impl std::fmt::Display for Str"
	at := strings.Index(rt, common)
	if at < 0 || !strings.HasPrefix(rt, goStringRuntime) {
		fail("codegen", "unexpected string runtime shape")
	}
	rt = sharedStringPrefix + rt[at:]
	rt = strings.ReplaceAll(rt, "Str(Rc::new(s.bytes().repeat(count)))", "Str::from_vec(s.bytes().repeat(count))")
	if c.usesStringBuilder {
		if strings.Count(rt, stringAppendRuntime) != 1 {
			fail("codegen", "unexpected string builder runtime shape")
		}
		rt = strings.Replace(rt, stringAppendRuntime, sharedStringBuilderAppend, 1)
	}
	c.files[field] = []byte(rt)
}

const sharedStringPrefix = `
use std::io::Write;
use std::rc::Rc;

#[derive(Clone, Debug, Default)]
pub struct Str(Rc<Vec<u8>>, usize, usize);

impl Str {
    pub(crate) fn from_vec(b:Vec<u8>)->Self{
        let len=b.len();
        Self(Rc::new(b),0,len)
    }
    pub fn new(b:&[u8])->Self{Self::from_vec(b.to_vec())}
    pub fn bytes(&self)->&[u8]{&self.0[self.1..self.2]}
    pub fn len(&self)->usize{self.2-self.1}
    pub fn get(&self,i:usize)->u8{self.bytes()[i]}
    pub fn view(&self, low:Option<usize>, high:Option<usize>)->Self{
        let (lo,hi)=(low.unwrap_or(0),high.unwrap_or(self.len()));
        assert!(lo<=hi && hi<=self.len(),"string slice bounds out of range");
        Self(self.0.clone(),self.1+lo,self.1+hi)
    }
    pub fn char_indices(&self)->impl Iterator<Item=(usize,i32)>+'_{
        let b=self.bytes();
        let mut i=0;
        std::iter::from_fn(move||{
            if i==b.len(){return None;}
            let old=i;
            let (c,n)=raw_rune(&b[i..]);
            i+=n;
            Some((old,c))
        })
    }
}

// The input is nonempty. Go advances by one byte for any invalid encoding,
// including an invalid or unfinished multi-byte prefix.
pub(crate) fn raw_rune(b:&[u8])->(i32,usize){
    let width=match b[0]{0..=127=>1,194..=223=>2,224..=239=>3,240..=244=>4,_=>0};
    if let Some(c)=b.get(..width).and_then(|s|std::str::from_utf8(s).ok()).and_then(|s|s.chars().next()){
        (c as i32,width)
    }else{(0xfffd,1)}
}
impl PartialEq for Str {
    fn eq(&self, other:&Self)->bool {self.bytes()==other.bytes()}
}
impl Eq for Str {}
impl PartialOrd for Str {
    fn partial_cmp(&self, other:&Self)->Option<std::cmp::Ordering>{Some(self.cmp(other))}
}
impl Ord for Str {
    fn cmp(&self, other:&Self)->std::cmp::Ordering{self.bytes().cmp(other.bytes())}
}
impl std::ops::Add<&Str> for Str {
    type Output=Self;
    fn add(mut self,right:&Str)->Self{
        if self.len()==0 {return right.clone();}
        if right.len()==0 {return self;}
        if self.1!=0 || self.2!=self.0.len(){
            let mut b=Vec::with_capacity(self.len()+right.len());
            b.extend_from_slice(self.bytes());
            b.extend_from_slice(right.bytes());
            return Self::from_vec(b);
        }
        Rc::make_mut(&mut self.0).extend_from_slice(right.bytes());
        self.2=self.0.len();
        self
    }
}
`

const sharedStringBuilderAppend = `
impl Str {
    // The builder owns a full view. Clones returned by String retain their
    // immutable range and backing; only this builder's stored view grows.
    pub(crate) fn append_raw(&mut self, bytes: &[u8]) {
        if !bytes.is_empty() {
            debug_assert_eq!(self.1, 0);
            debug_assert_eq!(self.2, self.0.len());
            Rc::make_mut(&mut self.0).extend_from_slice(bytes);
            self.2 = self.0.len();
        }
    }
}
`
