//! Reusable scalar Go fmt semantics. Typed IR validates the supported
//! directives and actual dynamic argument domain before emission. The
//! generated program owns literal pieces and typed format specifications,
//! not a per-source formatter and not Rust Debug/Display substitutions.
//! Raw Go strings retain their bytes, including malformed UTF-8.

use crate::go_interface::{FormatFault, InterfaceValue, ScalarAtom};
use crate::go_interface_std::FormatKeys;

pub const SHARP:u8=1;
pub const ZERO:u8=2;
pub const PLUS:u8=4;
pub const MINUS:u8=8;
pub const SPACE:u8=16;
#[derive(Clone,Copy,Debug)]
pub struct Spec {
    pub verb:u8,
    pub flags:u8,
    pub width:Option<usize>,
    pub precision:Option<usize>,
}
impl Spec {
    pub fn default_value()->Self{Self{verb:b'v',flags:0,width:None,precision:None}}
    pub fn verbose_fields(self)->bool{self.verb==b'v'&&self.has(PLUS)}
    pub fn ordinary_aggregate(self)->bool{self.verb==b'v'&&self.flags&!PLUS==0&&self.width.is_none()&&self.precision.is_none()}
    pub fn go_syntax(self)->bool{self.verb==b'v'&&self.flags==SHARP&&self.width.is_none()&&self.precision.is_none()}
    pub fn byte_text(self)->bool{matches!(self.verb,b's'|b'q'|b'x'|b'X')}
    pub fn byte_decimal(self)->bool{self.verb==b'd'&&self.flags==0&&self.width.is_none()&&self.precision.is_none()}
    fn has(self,flag:u8)->bool{self.flags&flag!=0}
    fn without(self,flag:u8)->Self{Self{flags:self.flags&!flag,..self}}
}
pub enum Piece {
    Literal(Vec<u8>),
    Value{index:usize,spec:Spec},
}
#[derive(Clone,Debug,PartialEq,Eq)]
pub enum ScalarFormatFault {
    Unsupported,
    MissingArgument,
    Method(FormatFault),
}
impl From<FormatFault> for ScalarFormatFault {
    fn from(fault:FormatFault)->Self{Self::Method(fault)}
}

// Go's malformed UTF-8 decoder consumes one byte per invalid prefix;
// the generated string ABI is raw bytes, never from_utf8_lossy.
fn raw_rune(bytes:&[u8])->(u32,usize){
    let first=bytes[0];
    if first<128{return (u32::from(first),1);}
    let n=match first{0xc2..=0xdf=>2,0xe0..=0xef=>3,0xf0..=0xf4=>4,_=>0};
    if n!=0{
        if let Some(c)=bytes.get(..n).and_then(|b|std::str::from_utf8(b).ok()).and_then(|s|s.chars().next()){
            return (c as u32,n);
        }
    }
    (0xfffd,1)
}
fn rune_count(bytes:&[u8])->usize{
    let mut i=0;let mut n=0;
    while i<bytes.len(){i+=raw_rune(&bytes[i..]).1;n+=1;}
    n
}
fn truncate_runes(bytes:&[u8],precision:Option<usize>)->&[u8]{
    let Some(limit)=precision else{return bytes};
    let mut i=0;
    for _ in 0..limit{if i==bytes.len(){break;}i+=raw_rune(&bytes[i..]).1;}
    &bytes[..i]
}
fn pad(mut body:Vec<u8>,spec:Spec)->Vec<u8>{
    let missing=spec.width.unwrap_or(0).saturating_sub(rune_count(&body));
    if missing==0{return body;}
    if spec.has(MINUS){body.extend(std::iter::repeat_n(b' ',missing));body}
    else{
        let ch=if spec.has(ZERO){b'0'}else{b' '};
        let mut out=vec![ch;missing];out.append(&mut body);out
    }
}
fn string_value(bytes:&[u8],spec:Spec)->Vec<u8>{
    pad(truncate_runes(bytes,spec.precision).to_vec(),spec)
}
fn printable(r:u32)->bool{
    // Actual Go strconv.IsPrint intervals, generated once at translation
    // using the pinned compiler toolchain. The Rust executable has no
    // Go or Unicode-library version dependency.
    GO_FMT_PRINT_RANGES.binary_search_by(|&(lo,hi)|{
        if hi<r{std::cmp::Ordering::Less}else if lo>r{std::cmp::Ordering::Greater}else{std::cmp::Ordering::Equal}
    }).is_ok()
}
fn backquotable(bytes:&[u8])->bool{
    let mut i=0;
    while i<bytes.len(){
        let(r,n)=raw_rune(&bytes[i..]);i+=n;
        if n>1{if r==0xfeff{return false;}continue;}
        if r==0xfffd||(r<32&&r!=9)||r==96||r==127{return false;}
    }
    true
}
fn escaped_code(out:&mut Vec<u8>,r:u32,quote:u8,ascii:bool){
    use std::io::Write;
    if r==u32::from(quote)||r==92{out.push(b'\\');out.push(r as u8);return;}
    match r{
        7=>out.extend_from_slice(b"\\a"),8=>out.extend_from_slice(b"\\b"),
        12=>out.extend_from_slice(b"\\f"),10=>out.extend_from_slice(b"\\n"),
        13=>out.extend_from_slice(b"\\r"),9=>out.extend_from_slice(b"\\t"),
        11=>out.extend_from_slice(b"\\v"),
        r if r<32||r==127=>{write!(out,"\\x{:02x}",r).unwrap();}
        r if printable(r)&&(!ascii||r<128)=>{
            let mut buf=[0u8;4];out.extend_from_slice(char::from_u32(r).unwrap().encode_utf8(&mut buf).as_bytes());
        }
        r if r<=0xffff=>{write!(out,"\\u{:04x}",r).unwrap();}
        r=>{write!(out,"\\U{:08x}",r).unwrap();}
    }
}
fn quote_string(bytes:&[u8],spec:Spec)->Vec<u8>{
    use std::io::Write;
    let bytes=truncate_runes(bytes,spec.precision);
    if spec.has(SHARP)&&backquotable(bytes){
        let mut out=vec![b'\x60'];out.extend_from_slice(bytes);out.push(b'\x60');return pad(out,spec);
    }
    let mut out=vec![b'"'];let mut i=0;
    while i<bytes.len(){
        let(r,n)=raw_rune(&bytes[i..]);
        if r==0xfffd&&n==1{write!(out,"\\x{:02x}",bytes[i]).unwrap();}
        else{escaped_code(&mut out,r,b'"',spec.has(PLUS));}
        i+=n;
    }
    out.push(b'"');pad(out,spec)
}
// The actual strconv.Quote operation uses the same normal double-quoted
// raw-byte Go escaping, with no fmt width, precision or flag.
pub(crate) fn strconv_quote(bytes:&[u8])->Vec<u8>{
    quote_string(bytes,Spec{verb:b'q',flags:0,width:None,precision:None})
}
fn quote_rune(value:u64,spec:Spec)->Vec<u8>{
    let r=if value<=0x10ffff{char::from_u32(value as u32).unwrap_or('\u{fffd}')}else{'\u{fffd}'};
    let mut out=vec![b'\''];escaped_code(&mut out,r as u32,b'\'',spec.has(PLUS));out.push(b'\'');pad(out,spec)
}
fn unicode_value(value:u64,spec:Spec)->Vec<u8>{
    let mut digits=radix(value,16,true);
    let need=spec.precision.unwrap_or(4).max(4);
    if digits.len()<need{let mut zeros=vec![b'0';need-digits.len()];zeros.append(&mut digits);digits=zeros;}
    let mut out=b"U+".to_vec();out.append(&mut digits);
    if spec.has(SHARP)&&value<=0x10ffff&&printable(value as u32){
        let mut buf=[0u8;4];let ch=char::from_u32(value as u32).unwrap();
        out.extend_from_slice(b" '");out.extend_from_slice(ch.encode_utf8(&mut buf).as_bytes());out.push(b'\'');
    }
    pad(out,spec.without(ZERO))
}
fn radix(mut n:u64,base:u64,upper:bool)->Vec<u8>{
    let table=if upper{b"0123456789ABCDEF"}else{b"0123456789abcdef"};
    let mut out=Vec::new();
    loop{out.push(table[(n%base)as usize]);n/=base;if n==0{break;}}
    out.reverse();out
}
fn text_hex(bytes:&[u8],spec:Spec)->Vec<u8>{
    let bytes=&bytes[..bytes.len().min(spec.precision.unwrap_or(bytes.len()))];
    let upper=spec.verb==b'X';let table=if upper{b"0123456789ABCDEF"}else{b"0123456789abcdef"};
    let prefix=if upper{b"0X"}else{b"0x"};
    let mut out=Vec::new();
    for (i,&b) in bytes.iter().enumerate(){
        if i!=0&&spec.has(SPACE){out.push(b' ');}
        if spec.has(SHARP)&&(i==0||spec.has(SPACE)){out.extend_from_slice(prefix);}
        out.push(table[(b>>4)as usize]);out.push(table[(b&15)as usize]);
    }
    pad(out,spec)
}
fn integer(value:u64,signed:bool,spec:Spec)->Result<Vec<u8>,ScalarFormatFault>{
    if spec.verb==b'c'{
        let r=if value<=0x10ffff{char::from_u32(value as u32).unwrap_or('\u{fffd}')}else{'\u{fffd}'};
        let mut buf=[0u8;4];return Ok(pad(r.encode_utf8(&mut buf).as_bytes().to_vec(),spec));
    }
    if spec.verb==b'q'{return Ok(quote_rune(value,spec));}
    if spec.verb==b'U'{return Ok(unicode_value(value,spec));}
    let (base,upper)=match spec.verb{b'd'|b'v'=>(10,false),b'b'=>(2,false),b'o'|b'O'=>(8,false),b'x'=>(16,false),b'X'=>(16,true),_=>return Err(ScalarFormatFault::Unsupported)};
    let negative=signed&&(value as i64)<0;
    let absolute=if negative{value.wrapping_neg()}else{value};
    if spec.precision==Some(0)&&absolute==0{return Ok(pad(Vec::new(),spec.without(ZERO)));}
    let mut digits=radix(absolute,base,upper);
    let sign=if negative{Some(b'-')}else if spec.has(PLUS){Some(b'+')}else if spec.has(SPACE){Some(b' ')}else{None};
    // Go's zero-width setting is decimal precision excluding the sign;
    // the radix prefix is added after those leading zero digits.
    let wanted=spec.precision.unwrap_or_else(||{
        if spec.has(ZERO)&&!spec.has(MINUS){spec.width.unwrap_or(0).saturating_sub((sign.is_some() as usize))}else{0}
    });
    if wanted>digits.len(){let mut z=vec![b'0';wanted-digits.len()];z.append(&mut digits);digits=z;}
    let mut out=Vec::new();if let Some(s)=sign{out.push(s);}
    if spec.verb==b'O'{out.extend_from_slice(b"0o");}
    if spec.has(SHARP){
        match base{
            2=>out.extend_from_slice(b"0b"),
            8=>if digits[0]!=b'0'{out.push(b'0');},
            16=>out.extend_from_slice(if upper{b"0X"}else{b"0x"}),
            _=>{}
        }
    }
    out.append(&mut digits);
    Ok(pad(out,spec.without(ZERO)))
}

// Exact binary64 -> finite decimal digits. A binary float represents an
// integer mantissa times a power of two. For a negative exponent,
// multiplying by 5^-e and placing the corresponding decimal point is
// exact. Use a small base-1e9 integer, never binary floating arithmetic
// for decimal rounding.
fn exact_decimal(value:f64)->(Vec<u8>,i32){
    let bits=value.to_bits()&0x7fff_ffff_ffff_ffff;
    let raw_exp=((bits>>52)&0x7ff)as i32;
    let frac=bits&((1u64<<52)-1);
    let (mantissa,exponent)=if raw_exp==0{(frac,-1074)}else{(frac|(1u64<<52),raw_exp-1023-52)};
    if mantissa==0{return (vec![b'0'],1);}
    const BASE:u64=1_000_000_000;
    let mut n=mantissa;let mut limbs=Vec::new();
    while n!=0{limbs.push((n%BASE)as u32);n/=BASE;}
    let mul=if exponent<0{5u64}else{2u64};
    for _ in 0..exponent.unsigned_abs(){
        let mut carry=0u64;
        for d in &mut limbs{let v=u64::from(*d)*mul+carry;*d=(v%BASE)as u32;carry=v/BASE;}
        if carry!=0{limbs.push(carry as u32);}
    }
    use std::io::Write;
    let mut digits=Vec::new();
    write!(&mut digits,"{}",limbs.pop().unwrap()).unwrap();
    for limb in limbs.into_iter().rev(){write!(&mut digits,"{:09}",limb).unwrap();}
    let decimal_point=digits.len()as i32+exponent.min(0);
    while digits.len()>1&&digits.last()==Some(&b'0'){digits.pop();}
    (digits,decimal_point)
}
fn trim_zeroes(digits:&mut Vec<u8>){while digits.len()>1&&digits.last()==Some(&b'0'){digits.pop();}}
// Round the exact finite decimal to a requested count of leading
// digits, with Go's nearest-even rule. dp is a decimal point position,
// not the number of stored digits, so carry may advance it.
fn round_decimal(mut digits:Vec<u8>,mut dp:i32,keep:i32)->(Vec<u8>,i32){
    if digits.as_slice()==b"0"{return (digits,1);}
    if keep>=digits.len()as i32{return (digits,dp);}
    if keep<0{return (vec![b'0'],1);}
    let k=keep as usize;
    let first=digits[k];
    let up=first>b'5'||first==b'5'&&(digits[k+1..].iter().any(|&x|x!=b'0')||k!=0&&(digits[k-1]-b'0')%2==1);
    digits.truncate(k);
    if k==0{
        return if up{(vec![b'1'],dp+1)}else{(vec![b'0'],1)};
    }
    if up{
        match digits.iter().rposition(|&x|x!=b'9'){
            Some(i)=>{digits[i]+=1;for d in &mut digits[i+1..]{*d=b'0';}}
            None=>{digits=vec![b'1'];dp+=1;}
        }
    }
    trim_zeroes(&mut digits);
    (digits,dp)
}
fn digit_at(digits:&[u8],i:i32)->u8{
    if i<0{b'0'}else{digits.get(i as usize).copied().unwrap_or(b'0')}
}
fn fixed_layout(digits:&[u8],dp:i32,frac:usize,point:bool)->Vec<u8>{
    let mut out=Vec::new();
    if dp<=0{out.push(b'0');}else{for i in 0..dp{out.push(digit_at(digits,i));}}
    if frac!=0||point{out.push(b'.');}
    for i in 0..frac{out.push(digit_at(digits,dp+i as i32));}
    out
}
fn scientific_layout(digits:&[u8],dp:i32,frac:usize,point:bool,upper:bool)->Vec<u8>{
    let mut out=vec![digits[0]];
    if frac!=0||point{out.push(b'.');}
    for i in 0..frac{out.push(digit_at(digits,i as i32+1));}
    out.push(if upper{b'E'}else{b'e'});
    let exp=dp-1;out.push(if exp<0{b'-'}else{b'+'});
    use std::io::Write;write!(&mut out,"{:02}",exp.unsigned_abs()).unwrap();out
}
fn sharp_general(mut body:Vec<u8>,precision:usize)->Vec<u8>{
    let exponent=body.iter().position(|&x|x==b'e'||x==b'E').unwrap_or(body.len());
    let tail=body.split_off(exponent);
    let mut seen=false;let mut significant=0usize;let mut point=false;
    for &d in &body{
        if d==b'.'{point=true;continue;}
        if d!=b'0'{seen=true;}
        if seen{significant+=1;}
    }
    if !point{
        if body.as_slice()==b"0"{significant=1;}
        body.push(b'.');
    }
    body.extend(std::iter::repeat_n(b'0',precision.saturating_sub(significant)));
    body.extend(tail);body
}
pub fn shortest_f32(v:&f32)->Vec<u8>{let mut bytes=Vec::new();append_go_shortest_f32(&mut bytes,*v);bytes}
pub fn shortest_f64(v:&f64)->Vec<u8>{let mut bytes=Vec::new();append_go_shortest_f64(&mut bytes,*v);bytes}
fn floating(value:f64,size:u8,spec:Spec)->Result<Vec<u8>,ScalarFormatFault>{
    let verb=if spec.verb==b'F'{b'f'}else if spec.verb==b'v'{b'g'}else{spec.verb};
    let upper=verb==b'E'||verb==b'G';
    if !matches!(verb,b'f'|b'e'|b'E'|b'g'|b'G'){return Err(ScalarFormatFault::Unsupported);}
    let positive_sign=if spec.has(PLUS){b'+'}else if spec.has(SPACE){b' '}else{b'+'};
    if value.is_nan(){
        let mut out=Vec::new();
        if spec.has(PLUS)||spec.has(SPACE){out.push(positive_sign);}
        out.extend_from_slice(b"NaN");return Ok(pad(out,spec.without(ZERO)));
    }
    if value.is_infinite(){
        let mut out=vec![if value.is_sign_negative(){b'-'}else{positive_sign}];
        out.extend_from_slice(b"Inf");return Ok(pad(out,spec.without(ZERO)));
    }
    let absolute=value.abs();
    let mut body;
    if matches!(verb,b'g'|b'G')&&spec.precision.is_none(){
        body=if size==32{shortest_f32(&(absolute as f32))}else{shortest_f64(&absolute)};
        if upper{for c in &mut body{if *c==b'e'{*c=b'E';}}}
        if spec.has(SHARP){body=sharp_general(body,6);}
    }else{
        let (digits,dp)=exact_decimal(absolute);
        let precision=spec.precision.unwrap_or(6);
        if verb==b'f'{
            let (digits,dp)=round_decimal(digits,dp,dp+precision as i32);
            body=fixed_layout(&digits,dp,precision,spec.has(SHARP));
        }else if verb==b'e'||verb==b'E'{
            let (digits,dp)=round_decimal(digits,dp,precision as i32+1);
            body=scientific_layout(&digits,dp,precision,spec.has(SHARP),upper);
        }else{
            let significant=precision.max(1);
            let (digits,dp)=round_decimal(digits,dp,significant as i32);
            let exponent=dp-1;
            if exponent < -4 || exponent >= significant as i32 {
                body=scientific_layout(&digits,dp,digits.len().saturating_sub(1),false,upper);
            }else{
                let frac=(digits.len()as i32-dp).max(0)as usize;
                body=fixed_layout(&digits,dp,frac,false);
            }
            if spec.has(SHARP){body=sharp_general(body,precision);}
        }
    }
    let sign=if value.is_sign_negative(){Some(b'-')}else if spec.has(PLUS){Some(b'+')}else if spec.has(SPACE){Some(b' ')}else{None};
    if let Some(sign)=sign{
        let mut out=vec![sign];
        if spec.has(ZERO)&&!spec.has(MINUS){
            out.extend(std::iter::repeat_n(b'0',spec.width.unwrap_or(0).saturating_sub(body.len()+1)));
        }
        out.append(&mut body);Ok(pad(out,spec.without(ZERO)))
    }else{Ok(pad(body,spec))}
}
fn render_text(bytes:&[u8],spec:Spec)->Result<Vec<u8>,ScalarFormatFault>{
    match spec.verb{
        b'v'|b's'=>Ok(string_value(bytes,spec)),
        b'q'=>Ok(quote_string(bytes,spec)),
        b'x'|b'X'=>Ok(text_hex(bytes,spec)),
        _=>Err(ScalarFormatFault::Unsupported),
    }
}
fn render_atom(atom:ScalarAtom,spec:Spec)->Result<Vec<u8>,ScalarFormatFault>{
    match atom{
        ScalarAtom::Bool(v)=>if matches!(spec.verb,b'v'|b't'){
            Ok(pad(if v{b"true".to_vec()}else{b"false".to_vec()},spec))
        }else{Err(ScalarFormatFault::Unsupported)},
        ScalarAtom::Signed(v)=>integer(v as u64,true,spec),
        ScalarAtom::Unsigned(v)=>integer(v,false,spec),
        ScalarAtom::Text(v)=>render_text(&v,spec),
        ScalarAtom::Float32(v)=>floating(v as f64,32,spec),
        ScalarAtom::Float64(v)=>floating(v,64,spec),
    }
}
pub fn argument(value:&InterfaceValue,spec:Spec,keys:FormatKeys)->Result<Vec<u8>,ScalarFormatFault>{
    // %T is handled before user formatting methods, as in Go. The
    // typed compiler proves that this dynamic type spelling is covered.
    if spec.verb==b'T'{
        let Some(t)=value.dynamic_type()else{return Ok(pad(b"<nil>".to_vec(),spec));};
        return Ok(string_value(t.name.as_bytes(),spec));
    }
    if value.is_nil(){
        return if spec.verb==b'v'{Ok(pad(b"<nil>".to_vec(),spec))}else{Err(ScalarFormatFault::Unsupported)};
    }
    if spec.verb==b'v'&&spec.has(SHARP)&&!spec.go_syntax(){return Err(ScalarFormatFault::Unsupported);}
    if value.implements(&[keys.formatter]){return Err(ScalarFormatFault::Unsupported);}
    // %#v suppresses ordinary Error/Stringer. The actual typed proof
    // has excluded a possible GoStringer/Formatter callback.
    if spec.go_syntax(){
        if let Some(atom)=value.scalar_atom(){return aggregate_syntax_scalar(atom,spec);}
        if let Some(rendered)=value.aggregate_render(spec){return rendered;}
        return Err(ScalarFormatFault::Unsupported);
    }
    let scalar_spec=if spec.verb==b'v'{spec.without(PLUS)}else{spec};
    if matches!(spec.verb,b'v'|b's'|b'q'|b'x'|b'X')&&
        (value.implements(&[keys.error])||value.implements(&[keys.stringer])){
        return render_text(&value.default_text(keys.error,keys.stringer,keys.formatter)?,scalar_spec);
    }
    if let Some(atom)=value.scalar_atom(){return render_atom(atom,scalar_spec);}
    if spec.ordinary_aggregate()||spec.byte_text()||spec.byte_decimal(){
        if let Some(rendered)=value.aggregate_render(spec){return rendered;}
    }
    Err(ScalarFormatFault::Unsupported)
}
// An aggregate formatter is generated only from the recursively
// admitted actual Go element/field types. +v field-name mode propagates
// through containers but is cleared when rendering an ordinary scalar.
pub fn aggregate_scalar(value:ScalarAtom,spec:Spec)->Result<Vec<u8>,ScalarFormatFault>{
    if !spec.ordinary_aggregate(){return Err(ScalarFormatFault::Unsupported);}
    render_atom(value,spec.without(PLUS))
}

// The proved nested direct value method supplies the same ordinary
// Error/Stringer text as Go; +v is a field-name flag, not a string flag.
pub fn aggregate_text(value:Vec<u8>,spec:Spec)->Result<Vec<u8>,ScalarFormatFault>{
    if !spec.ordinary_aggregate(){return Err(ScalarFormatFault::Unsupported);}
    render_text(&value,spec.without(PLUS))
}

// The pinned Go %#v scalar policy is not ordinary numeric sharp:
// signed integers remain decimal, unsigned values get a hex prefix,
// strings use ordinary double-quoted Go escaping, and other admitted
// scalars retain their default value text.
pub fn aggregate_syntax_scalar(value:ScalarAtom,spec:Spec)->Result<Vec<u8>,ScalarFormatFault>{
    if !spec.go_syntax(){return Err(ScalarFormatFault::Unsupported);}
    match value{
        ScalarAtom::Unsigned(v)=>integer(v,false,Spec{verb:b'x',flags:SHARP,width:None,precision:None}),
        ScalarAtom::Text(v)=>Ok(quote_string(&v,Spec{verb:b'q',flags:0,width:None,precision:None})),
        other=>render_atom(other,Spec::default_value()),
    }
}

// For actual uint8-kind arrays/slices the stock fmt byte special case
// uses the same raw string formatting routines for s/q/x/X. Plain d
// renders successive bounded numeric elements, not a string.
pub fn aggregate_bytes(bytes:&[u8],spec:Spec)->Result<Vec<u8>,ScalarFormatFault>{
    if spec.byte_text(){return render_text(bytes,spec);}
    if !spec.byte_decimal(){return Err(ScalarFormatFault::Unsupported);}
    let mut out=vec![b'['];
    for (j,byte) in bytes.iter().enumerate(){
        if j!=0{out.push(b' ');}
        out.extend(integer(u64::from(*byte),false,spec)?);
    }
    out.push(b']');Ok(out)
}
pub fn render(args:&[InterfaceValue],pieces:&[Piece],keys:FormatKeys)->Result<Vec<u8>,ScalarFormatFault>{
    let mut out=Vec::new();
    for piece in pieces{
        match piece{
            Piece::Literal(bytes)=>out.extend_from_slice(bytes),
            Piece::Value{index,spec}=>out.extend(argument(args.get(*index).ok_or(ScalarFormatFault::MissingArgument)?,*spec,keys)?),
        }
    }
    Ok(out)
}
pub fn print_discard(args:&[InterfaceValue],pieces:&[Piece],keys:FormatKeys)->Result<(),ScalarFormatFault>{
    use std::io::Write;
    let bytes=render(args,pieces,keys)?;
    let mut out=std::io::stdout().lock();
    let _=out.write_all(&bytes);let _=out.flush();Ok(())
}

#[cfg(test)]
mod tests{
    use super::*;
    fn spec(verb:u8,flags:u8,width:Option<usize>,precision:Option<usize>)->Spec{Spec{verb,flags,width,precision}}
    #[test]
    fn exact_decimal_rounding_and_raw_scalar_text(){
        assert_eq!(floating(2.5,64,spec(b'f',0,None,Some(0))).unwrap(),b"2");
        assert_eq!(floating(3.5,64,spec(b'f',0,None,Some(0))).unwrap(),b"4");
        assert_eq!(floating(9.999,64,spec(b'f',0,None,Some(2))).unwrap(),b"10.00");
        assert_eq!(floating(-0.0,64,spec(b'f',0,None,Some(2))).unwrap(),b"-0.00");
        assert_eq!(floating(0.00125,64,spec(b'e',0,None,Some(2))).unwrap(),b"1.25e-03");
        assert_eq!(floating(12345.0,64,spec(b'g',0,None,Some(3))).unwrap(),b"1.23e+04");
        assert_eq!(floating(1.25,32,spec(b'g',0,None,None)).unwrap(),b"1.25");
        assert_eq!(floating(f64::INFINITY,64,spec(b'f',ZERO,Some(6),None)).unwrap(),b"  +Inf");
        assert_eq!(integer((-42i64)as u64,true,spec(b'd',ZERO,Some(5),None)).unwrap(),b"-0042");
        assert_eq!(string_value("αβγ".as_bytes(),spec(b's',MINUS,Some(4),Some(2))),"αβ  ".as_bytes());
        assert_eq!(quote_string(&[b'a',255,b'\n'],spec(b'q',0,None,None)),b"\"a\\xff\\n\"");
        assert_eq!(unicode_value('Σ' as u64,spec(b'U',0,None,None)),b"U+03A3");
    }
}


// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in LICENSE-Go. This is a narrow Rust adaptation of Go 1.26.3's
// internal/strconv/ftoadbox.go, selected only for shortest decimal output.

fn go_short_dbox_trim(mut digits: u64, mut power: i32) -> (u64, i32) {
    while digits != 0 && digits % 10 == 0 {
        digits /= 10;
        power += 1;
    }
    (digits, power)
}

fn go_short_dbox_power(k: i32, e: i32) -> ((u64, u64), u32) {
    (GO_SHORTEST_FLOAT_DBOX_TABLE[(k + 348) as usize], (e + ((k * 108853) >> 15)) as u32)
}

fn go_short_dbox_power32(k: i32, e: i32) -> (u64, u32) {
    let ((hi, _), beta) = go_short_dbox_power(k, e);
    (hi.wrapping_add(u64::from(!(0..=27).contains(&k))), beta)
}

fn go_short_dbox_power64(k: i32, e: i32) -> ((u64, u64), u32) {
    let ((hi, lo), beta) = go_short_dbox_power(k, e);
    ((hi, lo.wrapping_add(u64::from(!(0..=55).contains(&k)))), beta)
}

fn go_short_dbox_parity32(n: u32, power: u64, beta: u32) -> (bool, bool) {
    let product = u64::from(n).wrapping_mul(power);
    ((product >> (64 - beta)) & 1 != 0, (product >> (32 - beta)) as u32 == 0)
}

// Full 64-by-128 multiplication in three 64-bit words. The intermediate
// sum is at most (2^64-1)^2 + (2^64-1); it fits in u128.
fn go_short_dbox_mul64(n: u64, power: (u64, u64)) -> (u64, u64, u64) {
    let lo = u128::from(n) * u128::from(power.1);
    let hi = u128::from(n) * u128::from(power.0) + (lo >> 64);
    ((hi >> 64) as u64, hi as u64, lo as u64)
}

fn go_short_dbox_parity64(n: u64, power: (u64, u64), beta: u32) -> (bool, bool) {
    let (_, mid, lo) = go_short_dbox_mul64(n, power);
    ((mid >> (64 - beta)) & 1 != 0, ((mid << beta) | (lo >> (64 - beta))) == 0)
}

fn go_short_dbox_short32(m: u32, e: i32, denorm: bool) -> (u64, i32) {
    if m == 1 << 23 && !denorm {
        // Asymmetric shorter interval at normal powers of two. Preserve
        // Go's exact conditional rounding; general ties-to-even differs.
        let k = -((e * 631305 - 261663) >> 21);
        let (p, beta) = go_short_dbox_power32(k, e);
        let mut xi = ((p - (p >> 25)) >> (40 - beta)) as u32;
        let zi = (p.wrapping_add(p >> 24) >> (40 - beta)) as u32;
        if e != 2 && e != 3 { xi += 1; }
        let q = zi / 10;
        if xi <= 10 * q { return go_short_dbox_trim(u64::from(q), -k + 1); }
        let mut rounded = ((p >> (39 - beta)) as u32 + 1) / 2;
        if e == -77 && rounded % 2 != 0 { rounded -= 1; }
        else if rounded < xi { rounded += 1; }
        return (u64::from(rounded), -k);
    }
    let k = -((e * 78913) >> 18);
    let (p, beta) = go_short_dbox_power32(1 + k, e);
    let u = ((m * 2 + 1) << beta) as u128;
    let hi = ((u * u128::from(p)) >> 32) as u64;
    let zi = (hi >> 32) as u32;
    let exact = hi as u32 == 0;
    let (mut s, mut r) = (zi / 100, zi % 100);
    let delta = (p >> (63 - beta)) as u32;
    if r < delta {
        if r != 0 || !exact || m % 2 == 0 {
            return go_short_dbox_trim(u64::from(s), -k + 1);
        }
        s -= 1;
        r = 100;
    } else if r == delta {
        let (parity, exact) = go_short_dbox_parity32(m * 2 - 1, p, beta);
        if parity || (exact && m % 2 == 0) {
            return go_short_dbox_trim(u64::from(s), -k + 1);
        }
    }
    let d = r + 5 - delta / 2;
    let mut rounded = 10 * s + d / 10;
    if d % 10 == 0 {
        let (parity, exact) = go_short_dbox_parity32(m * 2, p, beta);
        if parity != (d.wrapping_sub(5) % 2 != 0) || (exact && rounded % 2 != 0) {
            rounded -= 1;
        }
    }
    (u64::from(rounded), -k)
}

fn go_short_dbox_short64(m: u64, e: i32, denorm: bool) -> (u64, i32) {
    if m == 1 << 52 && !denorm {
        let k = -((e * 631305 - 261663) >> 21);
        let ((p, _), beta) = go_short_dbox_power64(k, e);
        let mut xi = (p - (p >> 54)) >> (11 - beta);
        let zi = p.wrapping_add(p >> 53) >> (11 - beta);
        if e != 2 && e != 3 { xi += 1; }
        let q = zi / 10;
        if xi <= 10 * q { return go_short_dbox_trim(q, -k + 1); }
        let mut rounded = ((p >> (10 - beta)) + 1) / 2;
        if e == -77 && rounded % 2 != 0 { rounded -= 1; }
        else if rounded < xi { rounded += 1; }
        return (rounded, -k);
    }
    let k = -((e * 78913) >> 18);
    let (p, beta) = go_short_dbox_power64(2 + k, e);
    let (zi, fraction, _) = go_short_dbox_mul64((m * 2 + 1) << beta, p);
    let (mut s, mut r) = (zi / 1000, (zi % 1000) as u32);
    let delta = (p.0 >> (63 - beta)) as u32;
    if r < delta {
        if r != 0 || fraction != 0 || m % 2 == 0 {
            return go_short_dbox_trim(s, -k + 1);
        }
        s -= 1;
        r = 1000;
    } else if r == delta {
        let (parity, exact) = go_short_dbox_parity64(m * 2 - 1, p, beta);
        if parity || (exact && m % 2 == 0) { return go_short_dbox_trim(s, -k + 1); }
    }
    let d = r + 50 - delta / 2;
    let mut rounded = 10 * s + u64::from(d / 100);
    if d % 100 == 0 {
        let (parity, exact) = go_short_dbox_parity64(m * 2, p, beta);
        if parity != (d.wrapping_sub(50) % 2 != 0) || (exact && rounded % 2 != 0) {
            rounded -= 1;
        }
    }
    (rounded, -k)
}

#[derive(Clone, Copy)]
enum GoShortestLayout { General, Fixed }

fn go_short_dbox_write(out: &mut Vec<u8>, neg: bool, mantissa: u64, power: i32, layout: GoShortestLayout) {
    use std::io::Write as _;
    if neg { out.push(b'-'); }
    let digits = mantissa.to_string();
    let ds = digits.as_bytes();
    let place = ds.len() as i32 + power;
    let exp = place - 1;
    // The shortest digits and decimal point are identical in both layouts.
    // Only general notation switches to an exponent; fixed always pads with zeros.
    if matches!(layout, GoShortestLayout::Fixed) || (-4..6).contains(&exp) {
        if place <= 0 {
            out.extend_from_slice(b"0.");
            out.extend(std::iter::repeat_n(b'0', (-place) as usize));
            out.extend_from_slice(ds);
        } else {
            let place = place as usize;
            if place >= ds.len() {
                out.extend_from_slice(ds);
                out.extend(std::iter::repeat_n(b'0', place - ds.len()));
            } else {
                out.extend_from_slice(&ds[..place]);
                out.push(b'.');
                out.extend_from_slice(&ds[place..]);
            }
        }
    } else {
        out.push(ds[0]);
        if ds.len() > 1 { out.push(b'.'); out.extend_from_slice(&ds[1..]); }
        write!(out, "e{}{:02}", if exp < 0 {'-'} else {'+'}, exp.abs()).unwrap();
    }
}

// Keep raw significant digits and decimal place separate from layout.
// Native AppendFloat needs them to preserve the original append boundaries.
enum GoShortestDecimal {
    Special(&'static [u8]),
    Finite { neg: bool, digits: u64, power: i32 },
}

fn go_shortest_decimal_f32(x: f32) -> GoShortestDecimal {
    let bits = x.to_bits();
    let neg = bits >> 31 != 0;
    let biased = ((bits >> 23) & 0xff) as i32;
    let frac = bits & ((1 << 23) - 1);
    if biased == 0xff {
        return GoShortestDecimal::Special(if frac != 0 { b"NaN" } else if neg { b"-Inf" } else { b"+Inf" });
    }
    let (digits, power) = if biased == 0 && frac == 0 { (0, 0) }
        else { go_short_dbox_short32(frac | if biased == 0 {0} else {1 << 23}, biased.max(1) - 127 - 23, biased == 0) };
    GoShortestDecimal::Finite { neg, digits, power }
}

fn go_shortest_decimal_f64(x: f64) -> GoShortestDecimal {
    let bits = x.to_bits();
    let neg = bits >> 63 != 0;
    let biased = ((bits >> 52) & 0x7ff) as i32;
    let frac = bits & ((1 << 52) - 1);
    if biased == 0x7ff {
        return GoShortestDecimal::Special(if frac != 0 { b"NaN" } else if neg { b"-Inf" } else { b"+Inf" });
    }
    let (digits, power) = if biased == 0 && frac == 0 { (0, 0) }
        else { go_short_dbox_short64(frac | if biased == 0 {0} else {1 << 52}, biased.max(1) - 1023 - 52, biased == 0) };
    GoShortestDecimal::Finite { neg, digits, power }
}

fn append_go_shortest_layout(out: &mut Vec<u8>, value: GoShortestDecimal, layout: GoShortestLayout) {
    match value {
        GoShortestDecimal::Special(bytes) => out.extend_from_slice(bytes),
        GoShortestDecimal::Finite { neg, digits, power } => go_short_dbox_write(out, neg, digits, power, layout),
    }
}

pub(crate) fn append_go_shortest_f32(out: &mut Vec<u8>, x: f32) {
    append_go_shortest_layout(out, go_shortest_decimal_f32(x), GoShortestLayout::General);
}

pub(crate) fn append_go_shortest_f64(out: &mut Vec<u8>, x: f64) {
    append_go_shortest_layout(out, go_shortest_decimal_f64(x), GoShortestLayout::General);
}

pub(crate) fn append_go_shortest_fixed_f64(out: &mut Vec<u8>, x: f64) {
    append_go_shortest_layout(out, go_shortest_decimal_f64(x), GoShortestLayout::Fixed);
}

const GO_SHORTEST_FLOAT_DBOX_TABLE: [(u64,u64);696] = [
    (0xfa8fd5a0081c0288,0x1732c869cd60e453),
    (0x9c99e58405118195,0x0e7fbd42205c8eb4),
    (0xc3c05ee50655e1fa,0x521fac92a873b261),
    (0xf4b0769e47eb5a78,0xe6a797b752909ef9),
    (0x98ee4a22ecf3188b,0x9028bed2939a635c),
    (0xbf29dcaba82fdeae,0x7432ee873880fc33),
    (0xeef453d6923bd65a,0x113faa2906a13b3f),
    (0x9558b4661b6565f8,0x4ac7ca59a424c507),
    (0xbaaee17fa23ebf76,0x5d79bcf00d2df649),
    (0xe95a99df8ace6f53,0xf4d82c2c107973dc),
    (0x91d8a02bb6c10594,0x79071b9b8a4be869),
    (0xb64ec836a47146f9,0x9748e2826cdee284),
    (0xe3e27a444d8d98b7,0xfd1b1b2308169b25),
    (0x8e6d8c6ab0787f72,0xfe30f0f5e50e20f7),
    (0xb208ef855c969f4f,0xbdbd2d335e51a935),
    (0xde8b2b66b3bc4723,0xad2c788035e61382),
    (0x8b16fb203055ac76,0x4c3bcb5021afcc31),
    (0xaddcb9e83c6b1793,0xdf4abe242a1bbf3d),
    (0xd953e8624b85dd78,0xd71d6dad34a2af0d),
    (0x87d4713d6f33aa6b,0x8672648c40e5ad68),
    (0xa9c98d8ccb009506,0x680efdaf511f18c2),
    (0xd43bf0effdc0ba48,0x0212bd1b2566def2),
    (0x84a57695fe98746d,0x014bb630f7604b57),
    (0xa5ced43b7e3e9188,0x419ea3bd35385e2d),
    (0xcf42894a5dce35ea,0x52064cac828675b9),
    (0x818995ce7aa0e1b2,0x7343efebd1940993),
    (0xa1ebfb4219491a1f,0x1014ebe6c5f90bf8),
    (0xca66fa129f9b60a6,0xd41a26e077774ef6),
    (0xfd00b897478238d0,0x8920b098955522b4),
    (0x9e20735e8cb16382,0x55b46e5f5d5535b0),
    (0xc5a890362fddbc62,0xeb2189f734aa831d),
    (0xf712b443bbd52b7b,0xa5e9ec7501d523e4),
    (0x9a6bb0aa55653b2d,0x47b233c92125366e),
    (0xc1069cd4eabe89f8,0x999ec0bb696e840a),
    (0xf148440a256e2c76,0xc00670ea43ca250d),
    (0x96cd2a865764dbca,0x380406926a5e5728),
    (0xbc807527ed3e12bc,0xc605083704f5ecf2),
    (0xeba09271e88d976b,0xf7864a44c633682e),
    (0x93445b8731587ea3,0x7ab3ee6afbe0211d),
    (0xb8157268fdae9e4c,0x5960ea05bad82964),
    (0xe61acf033d1a45df,0x6fb92487298e33bd),
    (0x8fd0c16206306bab,0xa5d3b6d479f8e056),
    (0xb3c4f1ba87bc8696,0x8f48a4899877186c),
    (0xe0b62e2929aba83c,0x331acdabfe94de87),
    (0x8c71dcd9ba0b4925,0x9ff0c08b7f1d0b14),
    (0xaf8e5410288e1b6f,0x07ecf0ae5ee44dd9),
    (0xdb71e91432b1a24a,0xc9e82cd9f69d6150),
    (0x892731ac9faf056e,0xbe311c083a225cd2),
    (0xab70fe17c79ac6ca,0x6dbd630a48aaf406),
    (0xd64d3d9db981787d,0x092cbbccdad5b108),
    (0x85f0468293f0eb4e,0x25bbf56008c58ea5),
    (0xa76c582338ed2621,0xaf2af2b80af6f24e),
    (0xd1476e2c07286faa,0x1af5af660db4aee1),
    (0x82cca4db847945ca,0x50d98d9fc890ed4d),
    (0xa37fce126597973c,0xe50ff107bab528a0),
    (0xcc5fc196fefd7d0c,0x1e53ed49a96272c8),
    (0xff77b1fcbebcdc4f,0x25e8e89c13bb0f7a),
    (0x9faacf3df73609b1,0x77b191618c54e9ac),
    (0xc795830d75038c1d,0xd59df5b9ef6a2417),
    (0xf97ae3d0d2446f25,0x4b0573286b44ad1d),
    (0x9becce62836ac577,0x4ee367f9430aec32),
    (0xc2e801fb244576d5,0x229c41f793cda73f),
    (0xf3a20279ed56d48a,0x6b43527578c1110f),
    (0x9845418c345644d6,0x830a13896b78aaa9),
    (0xbe5691ef416bd60c,0x23cc986bc656d553),
    (0xedec366b11c6cb8f,0x2cbfbe86b7ec8aa8),
    (0x94b3a202eb1c3f39,0x7bf7d71432f3d6a9),
    (0xb9e08a83a5e34f07,0xdaf5ccd93fb0cc53),
    (0xe858ad248f5c22c9,0xd1b3400f8f9cff68),
    (0x91376c36d99995be,0x23100809b9c21fa1),
    (0xb58547448ffffb2d,0xabd40a0c2832a78a),
    (0xe2e69915b3fff9f9,0x16c90c8f323f516c),
    (0x8dd01fad907ffc3b,0xae3da7d97f6792e3),
    (0xb1442798f49ffb4a,0x99cd11cfdf41779c),
    (0xdd95317f31c7fa1d,0x40405643d711d583),
    (0x8a7d3eef7f1cfc52,0x482835ea666b2572),
    (0xad1c8eab5ee43b66,0xda3243650005eecf),
    (0xd863b256369d4a40,0x90bed43e40076a82),
    (0x873e4f75e2224e68,0x5a7744a6e804a291),
    (0xa90de3535aaae202,0x711515d0a205cb36),
    (0xd3515c2831559a83,0x0d5a5b44ca873e03),
    (0x8412d9991ed58091,0xe858790afe9486c2),
    (0xa5178fff668ae0b6,0x626e974dbe39a872),
    (0xce5d73ff402d98e3,0xfb0a3d212dc8128f),
    (0x80fa687f881c7f8e,0x7ce66634bc9d0b99),
    (0xa139029f6a239f72,0x1c1fffc1ebc44e80),
    (0xc987434744ac874e,0xa327ffb266b56220),
    (0xfbe9141915d7a922,0x4bf1ff9f0062baa8),
    (0x9d71ac8fada6c9b5,0x6f773fc3603db4a9),
    (0xc4ce17b399107c22,0xcb550fb4384d21d3),
    (0xf6019da07f549b2b,0x7e2a53a146606a48),
    (0x99c102844f94e0fb,0x2eda7444cbfc426d),
    (0xc0314325637a1939,0xfa911155fefb5308),
    (0xf03d93eebc589f88,0x793555ab7eba27ca),
    (0x96267c7535b763b5,0x4bc1558b2f3458de),
    (0xbbb01b9283253ca2,0x9eb1aaedfb016f16),
    (0xea9c227723ee8bcb,0x465e15a979c1cadc),
    (0x92a1958a7675175f,0x0bfacd89ec191ec9),
    (0xb749faed14125d36,0xcef980ec671f667b),
    (0xe51c79a85916f484,0x82b7e12780e7401a),
    (0x8f31cc0937ae58d2,0xd1b2ecb8b0908810),
    (0xb2fe3f0b8599ef07,0x861fa7e6dcb4aa15),
    (0xdfbdcece67006ac9,0x67a791e093e1d49a),
    (0x8bd6a141006042bd,0xe0c8bb2c5c6d24e0),
    (0xaecc49914078536d,0x58fae9f773886e18),
    (0xda7f5bf590966848,0xaf39a475506a899e),
    (0x888f99797a5e012d,0x6d8406c952429603),
    (0xaab37fd7d8f58178,0xc8e5087ba6d33b83),
    (0xd5605fcdcf32e1d6,0xfb1e4a9a90880a64),
    (0x855c3be0a17fcd26,0x5cf2eea09a55067f),
    (0xa6b34ad8c9dfc06f,0xf42faa48c0ea481e),
    (0xd0601d8efc57b08b,0xf13b94daf124da26),
    (0x823c12795db6ce57,0x76c53d08d6b70858),
    (0xa2cb1717b52481ed,0x54768c4b0c64ca6e),
    (0xcb7ddcdda26da268,0xa9942f5dcf7dfd09),
    (0xfe5d54150b090b02,0xd3f93b35435d7c4c),
    (0x9efa548d26e5a6e1,0xc47bc5014a1a6daf),
    (0xc6b8e9b0709f109a,0x359ab6419ca1091b),
    (0xf867241c8cc6d4c0,0xc30163d203c94b62),
    (0x9b407691d7fc44f8,0x79e0de63425dcf1d),
    (0xc21094364dfb5636,0x985915fc12f542e4),
    (0xf294b943e17a2bc4,0x3e6f5b7b17b2939d),
    (0x979cf3ca6cec5b5a,0xa705992ceecf9c42),
    (0xbd8430bd08277231,0x50c6ff782a838353),
    (0xece53cec4a314ebd,0xa4f8bf5635246428),
    (0x940f4613ae5ed136,0x871b7795e136be99),
    (0xb913179899f68584,0x28e2557b59846e3f),
    (0xe757dd7ec07426e5,0x331aeada2fe589cf),
    (0x9096ea6f3848984f,0x3ff0d2c85def7621),
    (0xb4bca50b065abe63,0x0fed077a756b53a9),
    (0xe1ebce4dc7f16dfb,0xd3e8495912c62894),
    (0x8d3360f09cf6e4bd,0x64712dd7abbbd95c),
    (0xb080392cc4349dec,0xbd8d794d96aacfb3),
    (0xdca04777f541c567,0xecf0d7a0fc5583a0),
    (0x89e42caaf9491b60,0xf41686c49db57244),
    (0xac5d37d5b79b6239,0x311c2875c522ced5),
    (0xd77485cb25823ac7,0x7d633293366b828b),
    (0x86a8d39ef77164bc,0xae5dff9c02033197),
    (0xa8530886b54dbdeb,0xd9f57f830283fdfc),
    (0xd267caa862a12d66,0xd072df63c324fd7b),
    (0x8380dea93da4bc60,0x4247cb9e59f71e6d),
    (0xa46116538d0deb78,0x52d9be85f074e608),
    (0xcd795be870516656,0x67902e276c921f8b),
    (0x806bd9714632dff6,0x00ba1cd8a3db53b6),
    (0xa086cfcd97bf97f3,0x80e8a40eccd228a4),
    (0xc8a883c0fdaf7df0,0x6122cd128006b2cd),
    (0xfad2a4b13d1b5d6c,0x796b805720085f81),
    (0x9cc3a6eec6311a63,0xcbe3303674053bb0),
    (0xc3f490aa77bd60fc,0xbedbfc4411068a9c),
    (0xf4f1b4d515acb93b,0xee92fb5515482d44),
    (0x991711052d8bf3c5,0x751bdd152d4d1c4a),
    (0xbf5cd54678eef0b6,0xd262d45a78a0635d),
    (0xef340a98172aace4,0x86fb897116c87c34),
    (0x9580869f0e7aac0e,0xd45d35e6ae3d4da0),
    (0xbae0a846d2195712,0x8974836059cca109),
    (0xe998d258869facd7,0x2bd1a438703fc94b),
    (0x91ff83775423cc06,0x7b6306a34627ddcf),
    (0xb67f6455292cbf08,0x1a3bc84c17b1d542),
    (0xe41f3d6a7377eeca,0x20caba5f1d9e4a93),
    (0x8e938662882af53e,0x547eb47b7282ee9c),
    (0xb23867fb2a35b28d,0xe99e619a4f23aa43),
    (0xdec681f9f4c31f31,0x6405fa00e2ec94d4),
    (0x8b3c113c38f9f37e,0xde83bc408dd3dd04),
    (0xae0b158b4738705e,0x9624ab50b148d445),
    (0xd98ddaee19068c76,0x3badd624dd9b0957),
    (0x87f8a8d4cfa417c9,0xe54ca5d70a80e5d6),
    (0xa9f6d30a038d1dbc,0x5e9fcf4ccd211f4c),
    (0xd47487cc8470652b,0x7647c3200069671f),
    (0x84c8d4dfd2c63f3b,0x29ecd9f40041e073),
    (0xa5fb0a17c777cf09,0xf468107100525890),
    (0xcf79cc9db955c2cc,0x7182148d4066eeb4),
    (0x81ac1fe293d599bf,0xc6f14cd848405530),
    (0xa21727db38cb002f,0xb8ada00e5a506a7c),
    (0xca9cf1d206fdc03b,0xa6d90811f0e4851c),
    (0xfd442e4688bd304a,0x908f4a166d1da663),
    (0x9e4a9cec15763e2e,0x9a598e4e043287fe),
    (0xc5dd44271ad3cdba,0x40eff1e1853f29fd),
    (0xf7549530e188c128,0xd12bee59e68ef47c),
    (0x9a94dd3e8cf578b9,0x82bb74f8301958ce),
    (0xc13a148e3032d6e7,0xe36a52363c1faf01),
    (0xf18899b1bc3f8ca1,0xdc44e6c3cb279ac1),
    (0x96f5600f15a7b7e5,0x29ab103a5ef8c0b9),
    (0xbcb2b812db11a5de,0x7415d448f6b6f0e7),
    (0xebdf661791d60f56,0x111b495b3464ad21),
    (0x936b9fcebb25c995,0xcab10dd900beec34),
    (0xb84687c269ef3bfb,0x3d5d514f40eea742),
    (0xe65829b3046b0afa,0x0cb4a5a3112a5112),
    (0x8ff71a0fe2c2e6dc,0x47f0e785eaba72ab),
    (0xb3f4e093db73a093,0x59ed216765690f56),
    (0xe0f218b8d25088b8,0x306869c13ec3532c),
    (0x8c974f7383725573,0x1e414218c73a13fb),
    (0xafbd2350644eeacf,0xe5d1929ef90898fa),
    (0xdbac6c247d62a583,0xdf45f746b74abf39),
    (0x894bc396ce5da772,0x6b8bba8c328eb783),
    (0xab9eb47c81f5114f,0x066ea92f3f326564),
    (0xd686619ba27255a2,0xc80a537b0efefebd),
    (0x8613fd0145877585,0xbd06742ce95f5f36),
    (0xa798fc4196e952e7,0x2c48113823b73704),
    (0xd17f3b51fca3a7a0,0xf75a15862ca504c5),
    (0x82ef85133de648c4,0x9a984d73dbe722fb),
    (0xa3ab66580d5fdaf5,0xc13e60d0d2e0ebba),
    (0xcc963fee10b7d1b3,0x318df905079926a8),
    (0xffbbcfe994e5c61f,0xfdf17746497f7052),
    (0x9fd561f1fd0f9bd3,0xfeb6ea8bedefa633),
    (0xc7caba6e7c5382c8,0xfe64a52ee96b8fc0),
    (0xf9bd690a1b68637b,0x3dfdce7aa3c673b0),
    (0x9c1661a651213e2d,0x06bea10ca65c084e),
    (0xc31bfa0fe5698db8,0x486e494fcff30a62),
    (0xf3e2f893dec3f126,0x5a89dba3c3efccfa),
    (0x986ddb5c6b3a76b7,0xf89629465a75e01c),
    (0xbe89523386091465,0xf6bbb397f1135823),
    (0xee2ba6c0678b597f,0x746aa07ded582e2c),
    (0x94db483840b717ef,0xa8c2a44eb4571cdc),
    (0xba121a4650e4ddeb,0x92f34d62616ce413),
    (0xe896a0d7e51e1566,0x77b020baf9c81d17),
    (0x915e2486ef32cd60,0x0ace1474dc1d122e),
    (0xb5b5ada8aaff80b8,0x0d819992132456ba),
    (0xe3231912d5bf60e6,0x10e1fff697ed6c69),
    (0x8df5efabc5979c8f,0xca8d3ffa1ef463c1),
    (0xb1736b96b6fd83b3,0xbd308ff8a6b17cb2),
    (0xddd0467c64bce4a0,0xac7cb3f6d05ddbde),
    (0x8aa22c0dbef60ee4,0x6bcdf07a423aa96b),
    (0xad4ab7112eb3929d,0x86c16c98d2c953c6),
    (0xd89d64d57a607744,0xe871c7bf077ba8b7),
    (0x87625f056c7c4a8b,0x11471cd764ad4972),
    (0xa93af6c6c79b5d2d,0xd598e40d3dd89bcf),
    (0xd389b47879823479,0x4aff1d108d4ec2c3),
    (0x843610cb4bf160cb,0xcedf722a585139ba),
    (0xa54394fe1eedb8fe,0xc2974eb4ee658828),
    (0xce947a3da6a9273e,0x733d226229feea32),
    (0x811ccc668829b887,0x0806357d5a3f525f),
    (0xa163ff802a3426a8,0xca07c2dcb0cf26f7),
    (0xc9bcff6034c13052,0xfc89b393dd02f0b5),
    (0xfc2c3f3841f17c67,0xbbac2078d443ace2),
    (0x9d9ba7832936edc0,0xd54b944b84aa4c0d),
    (0xc5029163f384a931,0x0a9e795e65d4df11),
    (0xf64335bcf065d37d,0x4d4617b5ff4a16d5),
    (0x99ea0196163fa42e,0x504bced1bf8e4e45),
    (0xc06481fb9bcf8d39,0xe45ec2862f71e1d6),
    (0xf07da27a82c37088,0x5d767327bb4e5a4c),
    (0x964e858c91ba2655,0x3a6a07f8d510f86f),
    (0xbbe226efb628afea,0x890489f70a55368b),
    (0xeadab0aba3b2dbe5,0x2b45ac74ccea842e),
    (0x92c8ae6b464fc96f,0x3b0b8bc90012929d),
    (0xb77ada0617e3bbcb,0x09ce6ebb40173744),
    (0xe55990879ddcaabd,0xcc420a6a101d0515),
    (0x8f57fa54c2a9eab6,0x9fa946824a12232d),
    (0xb32df8e9f3546564,0x47939822dc96abf9),
    (0xdff9772470297ebd,0x59787e2b93bc56f7),
    (0x8bfbea76c619ef36,0x57eb4edb3c55b65a),
    (0xaefae51477a06b03,0xede622920b6b23f1),
    (0xdab99e59958885c4,0xe95fab368e45eced),
    (0x88b402f7fd75539b,0x11dbcb0218ebb414),
    (0xaae103b5fcd2a881,0xd652bdc29f26a119),
    (0xd59944a37c0752a2,0x4be76d3346f0495f),
    (0x857fcae62d8493a5,0x6f70a4400c562ddb),
    (0xa6dfbd9fb8e5b88e,0xcb4ccd500f6bb952),
    (0xd097ad07a71f26b2,0x7e2000a41346a7a7),
    (0x825ecc24c873782f,0x8ed400668c0c28c8),
    (0xa2f67f2dfa90563b,0x728900802f0f32fa),
    (0xcbb41ef979346bca,0x4f2b40a03ad2ffb9),
    (0xfea126b7d78186bc,0xe2f610c84987bfa8),
    (0x9f24b832e6b0f436,0x0dd9ca7d2df4d7c9),
    (0xc6ede63fa05d3143,0x91503d1c79720dbb),
    (0xf8a95fcf88747d94,0x75a44c6397ce912a),
    (0x9b69dbe1b548ce7c,0xc986afbe3ee11aba),
    (0xc24452da229b021b,0xfbe85badce996168),
    (0xf2d56790ab41c2a2,0xfae27299423fb9c3),
    (0x97c560ba6b0919a5,0xdccd879fc967d41a),
    (0xbdb6b8e905cb600f,0x5400e987bbc1c920),
    (0xed246723473e3813,0x290123e9aab23b68),
    (0x9436c0760c86e30b,0xf9a0b6720aaf6521),
    (0xb94470938fa89bce,0xf808e40e8d5b3e69),
    (0xe7958cb87392c2c2,0xb60b1d1230b20e04),
    (0x90bd77f3483bb9b9,0xb1c6f22b5e6f48c2),
    (0xb4ecd5f01a4aa828,0x1e38aeb6360b1af3),
    (0xe2280b6c20dd5232,0x25c6da63c38de1b0),
    (0x8d590723948a535f,0x579c487e5a38ad0e),
    (0xb0af48ec79ace837,0x2d835a9df0c6d851),
    (0xdcdb1b2798182244,0xf8e431456cf88e65),
    (0x8a08f0f8bf0f156b,0x1b8e9ecb641b58ff),
    (0xac8b2d36eed2dac5,0xe272467e3d222f3f),
    (0xd7adf884aa879177,0x5b0ed81dcc6abb0f),
    (0x86ccbb52ea94baea,0x98e947129fc2b4e9),
    (0xa87fea27a539e9a5,0x3f2398d747b36224),
    (0xd29fe4b18e88640e,0x8eec7f0d19a03aad),
    (0x83a3eeeef9153e89,0x1953cf68300424ac),
    (0xa48ceaaab75a8e2b,0x5fa8c3423c052dd7),
    (0xcdb02555653131b6,0x3792f412cb06794d),
    (0x808e17555f3ebf11,0xe2bbd88bbee40bd0),
    (0xa0b19d2ab70e6ed6,0x5b6aceaeae9d0ec4),
    (0xc8de047564d20a8b,0xf245825a5a445275),
    (0xfb158592be068d2e,0xeed6e2f0f0d56712),
    (0x9ced737bb6c4183d,0x55464dd69685606b),
    (0xc428d05aa4751e4c,0xaa97e14c3c26b886),
    (0xf53304714d9265df,0xd53dd99f4b3066a8),
    (0x993fe2c6d07b7fab,0xe546a8038efe4029),
    (0xbf8fdb78849a5f96,0xde98520472bdd033),
    (0xef73d256a5c0f77c,0x963e66858f6d4440),
    (0x95a8637627989aad,0xdde7001379a44aa8),
    (0xbb127c53b17ec159,0x5560c018580d5d52),
    (0xe9d71b689dde71af,0xaab8f01e6e10b4a6),
    (0x9226712162ab070d,0xcab3961304ca70e8),
    (0xb6b00d69bb55c8d1,0x3d607b97c5fd0d22),
    (0xe45c10c42a2b3b05,0x8cb89a7db77c506a),
    (0x8eb98a7a9a5b04e3,0x77f3608e92adb242),
    (0xb267ed1940f1c61c,0x55f038b237591ed3),
    (0xdf01e85f912e37a3,0x6b6c46dec52f6688),
    (0x8b61313bbabce2c6,0x2323ac4b3b3da015),
    (0xae397d8aa96c1b77,0xabec975e0a0d081a),
    (0xd9c7dced53c72255,0x96e7bd358c904a21),
    (0x881cea14545c7575,0x7e50d64177da2e54),
    (0xaa242499697392d2,0xdde50bd1d5d0b9e9),
    (0xd4ad2dbfc3d07787,0x955e4ec64b44e864),
    (0x84ec3c97da624ab4,0xbd5af13bef0b113e),
    (0xa6274bbdd0fadd61,0xecb1ad8aeacdd58e),
    (0xcfb11ead453994ba,0x67de18eda5814af2),
    (0x81ceb32c4b43fcf4,0x80eacf948770ced7),
    (0xa2425ff75e14fc31,0xa1258379a94d028d),
    (0xcad2f7f5359a3b3e,0x096ee45813a04330),
    (0xfd87b5f28300ca0d,0x8bca9d6e188853fc),
    (0x9e74d1b791e07e48,0x775ea264cf55347d),
    (0xc612062576589dda,0x95364afe032a819d),
    (0xf79687aed3eec551,0x3a83ddbd83f52204),
    (0x9abe14cd44753b52,0xc4926a9672793542),
    (0xc16d9a0095928a27,0x75b7053c0f178293),
    (0xf1c90080baf72cb1,0x5324c68b12dd6338),
    (0x971da05074da7bee,0xd3f6fc16ebca5e03),
    (0xbce5086492111aea,0x88f4bb1ca6bcf584),
    (0xec1e4a7db69561a5,0x2b31e9e3d06c32e5),
    (0x9392ee8e921d5d07,0x3aff322e62439fcf),
    (0xb877aa3236a4b449,0x09befeb9fad487c2),
    (0xe69594bec44de15b,0x4c2ebe687989a9b3),
    (0x901d7cf73ab0acd9,0x0f9d37014bf60a10),
    (0xb424dc35095cd80f,0x538484c19ef38c94),
    (0xe12e13424bb40e13,0x2865a5f206b06fb9),
    (0x8cbccc096f5088cb,0xf93f87b7442e45d3),
    (0xafebff0bcb24aafe,0xf78f69a51539d748),
    (0xdbe6fecebdedd5be,0xb573440e5a884d1b),
    (0x89705f4136b4a597,0x31680a88f8953030),
    (0xabcc77118461cefc,0xfdc20d2b36ba7c3d),
    (0xd6bf94d5e57a42bc,0x3d32907604691b4c),
    (0x8637bd05af6c69b5,0xa63f9a49c2c1b10f),
    (0xa7c5ac471b478423,0x0fcf80dc33721d53),
    (0xd1b71758e219652b,0xd3c36113404ea4a8),
    (0x83126e978d4fdf3b,0x645a1cac083126e9),
    (0xa3d70a3d70a3d70a,0x3d70a3d70a3d70a3),
    (0xcccccccccccccccc,0xcccccccccccccccc),
    (0x8000000000000000,0x0000000000000000),
    (0xa000000000000000,0x0000000000000000),
    (0xc800000000000000,0x0000000000000000),
    (0xfa00000000000000,0x0000000000000000),
    (0x9c40000000000000,0x0000000000000000),
    (0xc350000000000000,0x0000000000000000),
    (0xf424000000000000,0x0000000000000000),
    (0x9896800000000000,0x0000000000000000),
    (0xbebc200000000000,0x0000000000000000),
    (0xee6b280000000000,0x0000000000000000),
    (0x9502f90000000000,0x0000000000000000),
    (0xba43b74000000000,0x0000000000000000),
    (0xe8d4a51000000000,0x0000000000000000),
    (0x9184e72a00000000,0x0000000000000000),
    (0xb5e620f480000000,0x0000000000000000),
    (0xe35fa931a0000000,0x0000000000000000),
    (0x8e1bc9bf04000000,0x0000000000000000),
    (0xb1a2bc2ec5000000,0x0000000000000000),
    (0xde0b6b3a76400000,0x0000000000000000),
    (0x8ac7230489e80000,0x0000000000000000),
    (0xad78ebc5ac620000,0x0000000000000000),
    (0xd8d726b7177a8000,0x0000000000000000),
    (0x878678326eac9000,0x0000000000000000),
    (0xa968163f0a57b400,0x0000000000000000),
    (0xd3c21bcecceda100,0x0000000000000000),
    (0x84595161401484a0,0x0000000000000000),
    (0xa56fa5b99019a5c8,0x0000000000000000),
    (0xcecb8f27f4200f3a,0x0000000000000000),
    (0x813f3978f8940984,0x4000000000000000),
    (0xa18f07d736b90be5,0x5000000000000000),
    (0xc9f2c9cd04674ede,0xa400000000000000),
    (0xfc6f7c4045812296,0x4d00000000000000),
    (0x9dc5ada82b70b59d,0xf020000000000000),
    (0xc5371912364ce305,0x6c28000000000000),
    (0xf684df56c3e01bc6,0xc732000000000000),
    (0x9a130b963a6c115c,0x3c7f400000000000),
    (0xc097ce7bc90715b3,0x4b9f100000000000),
    (0xf0bdc21abb48db20,0x1e86d40000000000),
    (0x96769950b50d88f4,0x1314448000000000),
    (0xbc143fa4e250eb31,0x17d955a000000000),
    (0xeb194f8e1ae525fd,0x5dcfab0800000000),
    (0x92efd1b8d0cf37be,0x5aa1cae500000000),
    (0xb7abc627050305ad,0xf14a3d9e40000000),
    (0xe596b7b0c643c719,0x6d9ccd05d0000000),
    (0x8f7e32ce7bea5c6f,0xe4820023a2000000),
    (0xb35dbf821ae4f38b,0xdda2802c8a800000),
    (0xe0352f62a19e306e,0xd50b2037ad200000),
    (0x8c213d9da502de45,0x4526f422cc340000),
    (0xaf298d050e4395d6,0x9670b12b7f410000),
    (0xdaf3f04651d47b4c,0x3c0cdd765f114000),
    (0x88d8762bf324cd0f,0xa5880a69fb6ac800),
    (0xab0e93b6efee0053,0x8eea0d047a457a00),
    (0xd5d238a4abe98068,0x72a4904598d6d880),
    (0x85a36366eb71f041,0x47a6da2b7f864750),
    (0xa70c3c40a64e6c51,0x999090b65f67d924),
    (0xd0cf4b50cfe20765,0xfff4b4e3f741cf6d),
    (0x82818f1281ed449f,0xbff8f10e7a8921a4),
    (0xa321f2d7226895c7,0xaff72d52192b6a0d),
    (0xcbea6f8ceb02bb39,0x9bf4f8a69f764490),
    (0xfee50b7025c36a08,0x02f236d04753d5b4),
    (0x9f4f2726179a2245,0x01d762422c946590),
    (0xc722f0ef9d80aad6,0x424d3ad2b7b97ef5),
    (0xf8ebad2b84e0d58b,0xd2e0898765a7deb2),
    (0x9b934c3b330c8577,0x63cc55f49f88eb2f),
    (0xc2781f49ffcfa6d5,0x3cbf6b71c76b25fb),
    (0xf316271c7fc3908a,0x8bef464e3945ef7a),
    (0x97edd871cfda3a56,0x97758bf0e3cbb5ac),
    (0xbde94e8e43d0c8ec,0x3d52eeed1cbea317),
    (0xed63a231d4c4fb27,0x4ca7aaa863ee4bdd),
    (0x945e455f24fb1cf8,0x8fe8caa93e74ef6a),
    (0xb975d6b6ee39e436,0xb3e2fd538e122b44),
    (0xe7d34c64a9c85d44,0x60dbbca87196b616),
    (0x90e40fbeea1d3a4a,0xbc8955e946fe31cd),
    (0xb51d13aea4a488dd,0x6babab6398bdbe41),
    (0xe264589a4dcdab14,0xc696963c7eed2dd1),
    (0x8d7eb76070a08aec,0xfc1e1de5cf543ca2),
    (0xb0de65388cc8ada8,0x3b25a55f43294bcb),
    (0xdd15fe86affad912,0x49ef0eb713f39ebe),
    (0x8a2dbf142dfcc7ab,0x6e3569326c784337),
    (0xacb92ed9397bf996,0x49c2c37f07965404),
    (0xd7e77a8f87daf7fb,0xdc33745ec97be906),
    (0x86f0ac99b4e8dafd,0x69a028bb3ded71a3),
    (0xa8acd7c0222311bc,0xc40832ea0d68ce0c),
    (0xd2d80db02aabd62b,0xf50a3fa490c30190),
    (0x83c7088e1aab65db,0x792667c6da79e0fa),
    (0xa4b8cab1a1563f52,0x577001b891185938),
    (0xcde6fd5e09abcf26,0xed4c0226b55e6f86),
    (0x80b05e5ac60b6178,0x544f8158315b05b4),
    (0xa0dc75f1778e39d6,0x696361ae3db1c721),
    (0xc913936dd571c84c,0x03bc3a19cd1e38e9),
    (0xfb5878494ace3a5f,0x04ab48a04065c723),
    (0x9d174b2dcec0e47b,0x62eb0d64283f9c76),
    (0xc45d1df942711d9a,0x3ba5d0bd324f8394),
    (0xf5746577930d6500,0xca8f44ec7ee36479),
    (0x9968bf6abbe85f20,0x7e998b13cf4e1ecb),
    (0xbfc2ef456ae276e8,0x9e3fedd8c321a67e),
    (0xefb3ab16c59b14a2,0xc5cfe94ef3ea101e),
    (0x95d04aee3b80ece5,0xbba1f1d158724a12),
    (0xbb445da9ca61281f,0x2a8a6e45ae8edc97),
    (0xea1575143cf97226,0xf52d09d71a3293bd),
    (0x924d692ca61be758,0x593c2626705f9c56),
    (0xb6e0c377cfa2e12e,0x6f8b2fb00c77836c),
    (0xe498f455c38b997a,0x0b6dfb9c0f956447),
    (0x8edf98b59a373fec,0x4724bd4189bd5eac),
    (0xb2977ee300c50fe7,0x58edec91ec2cb657),
    (0xdf3d5e9bc0f653e1,0x2f2967b66737e3ed),
    (0x8b865b215899f46c,0xbd79e0d20082ee74),
    (0xae67f1e9aec07187,0xecd8590680a3aa11),
    (0xda01ee641a708de9,0xe80e6f4820cc9495),
    (0x884134fe908658b2,0x3109058d147fdcdd),
    (0xaa51823e34a7eede,0xbd4b46f0599fd415),
    (0xd4e5e2cdc1d1ea96,0x6c9e18ac7007c91a),
    (0x850fadc09923329e,0x03e2cf6bc604ddb0),
    (0xa6539930bf6bff45,0x84db8346b786151c),
    (0xcfe87f7cef46ff16,0xe612641865679a63),
    (0x81f14fae158c5f6e,0x4fcb7e8f3f60c07e),
    (0xa26da3999aef7749,0xe3be5e330f38f09d),
    (0xcb090c8001ab551c,0x5cadf5bfd3072cc5),
    (0xfdcb4fa002162a63,0x73d9732fc7c8f7f6),
    (0x9e9f11c4014dda7e,0x2867e7fddcdd9afa),
    (0xc646d63501a1511d,0xb281e1fd541501b8),
    (0xf7d88bc24209a565,0x1f225a7ca91a4226),
    (0x9ae757596946075f,0x3375788de9b06958),
    (0xc1a12d2fc3978937,0x0052d6b1641c83ae),
    (0xf209787bb47d6b84,0xc0678c5dbd23a49a),
    (0x9745eb4d50ce6332,0xf840b7ba963646e0),
    (0xbd176620a501fbff,0xb650e5a93bc3d898),
    (0xec5d3fa8ce427aff,0xa3e51f138ab4cebe),
    (0x93ba47c980e98cdf,0xc66f336c36b10137),
    (0xb8a8d9bbe123f017,0xb80b0047445d4184),
    (0xe6d3102ad96cec1d,0xa60dc059157491e5),
    (0x9043ea1ac7e41392,0x87c89837ad68db2f),
    (0xb454e4a179dd1877,0x29babe4598c311fb),
    (0xe16a1dc9d8545e94,0xf4296dd6fef3d67a),
    (0x8ce2529e2734bb1d,0x1899e4a65f58660c),
    (0xb01ae745b101e9e4,0x5ec05dcff72e7f8f),
    (0xdc21a1171d42645d,0x76707543f4fa1f73),
    (0x899504ae72497eba,0x6a06494a791c53a8),
    (0xabfa45da0edbde69,0x0487db9d17636892),
    (0xd6f8d7509292d603,0x45a9d2845d3c42b6),
    (0x865b86925b9bc5c2,0x0b8a2392ba45a9b2),
    (0xa7f26836f282b732,0x8e6cac7768d7141e),
    (0xd1ef0244af2364ff,0x3207d795430cd926),
    (0x8335616aed761f1f,0x7f44e6bd49e807b8),
    (0xa402b9c5a8d3a6e7,0x5f16206c9c6209a6),
    (0xcd036837130890a1,0x36dba887c37a8c0f),
    (0x802221226be55a64,0xc2494954da2c9789),
    (0xa02aa96b06deb0fd,0xf2db9baa10b7bd6c),
    (0xc83553c5c8965d3d,0x6f92829494e5acc7),
    (0xfa42a8b73abbf48c,0xcb772339ba1f17f9),
    (0x9c69a97284b578d7,0xff2a760414536efb),
    (0xc38413cf25e2d70d,0xfef5138519684aba),
    (0xf46518c2ef5b8cd1,0x7eb258665fc25d69),
    (0x98bf2f79d5993802,0xef2f773ffbd97a61),
    (0xbeeefb584aff8603,0xaafb550ffacfd8fa),
    (0xeeaaba2e5dbf6784,0x95ba2a53f983cf38),
    (0x952ab45cfa97a0b2,0xdd945a747bf26183),
    (0xba756174393d88df,0x94f971119aeef9e4),
    (0xe912b9d1478ceb17,0x7a37cd5601aab85d),
    (0x91abb422ccb812ee,0xac62e055c10ab33a),
    (0xb616a12b7fe617aa,0x577b986b314d6009),
    (0xe39c49765fdf9d94,0xed5a7e85fda0b80b),
    (0x8e41ade9fbebc27d,0x14588f13be847307),
    (0xb1d219647ae6b31c,0x596eb2d8ae258fc8),
    (0xde469fbd99a05fe3,0x6fca5f8ed9aef3bb),
    (0x8aec23d680043bee,0x25de7bb9480d5854),
    (0xada72ccc20054ae9,0xaf561aa79a10ae6a),
    (0xd910f7ff28069da4,0x1b2ba1518094da04),
    (0x87aa9aff79042286,0x90fb44d2f05d0842),
    (0xa99541bf57452b28,0x353a1607ac744a53),
    (0xd3fa922f2d1675f2,0x42889b8997915ce8),
    (0x847c9b5d7c2e09b7,0x69956135febada11),
    (0xa59bc234db398c25,0x43fab9837e699095),
    (0xcf02b2c21207ef2e,0x94f967e45e03f4bb),
    (0x8161afb94b44f57d,0x1d1be0eebac278f5),
    (0xa1ba1ba79e1632dc,0x6462d92a69731732),
    (0xca28a291859bbf93,0x7d7b8f7503cfdcfe),
    (0xfcb2cb35e702af78,0x5cda735244c3d43e),
    (0x9defbf01b061adab,0x3a0888136afa64a7),
    (0xc56baec21c7a1916,0x088aaa1845b8fdd0),
    (0xf6c69a72a3989f5b,0x8aad549e57273d45),
    (0x9a3c2087a63f6399,0x36ac54e2f678864b),
    (0xc0cb28a98fcf3c7f,0x84576a1bb416a7dd),
    (0xf0fdf2d3f3c30b9f,0x656d44a2a11c51d5),
    (0x969eb7c47859e743,0x9f644ae5a4b1b325),
    (0xbc4665b596706114,0x873d5d9f0dde1fee),
    (0xeb57ff22fc0c7959,0xa90cb506d155a7ea),
    (0x9316ff75dd87cbd8,0x09a7f12442d588f2),
    (0xb7dcbf5354e9bece,0x0c11ed6d538aeb2f),
    (0xe5d3ef282a242e81,0x8f1668c8a86da5fa),
    (0x8fa475791a569d10,0xf96e017d694487bc),
    (0xb38d92d760ec4455,0x37c981dcc395a9ac),
    (0xe070f78d3927556a,0x85bbe253f47b1417),
    (0x8c469ab843b89562,0x93956d7478ccec8e),
    (0xaf58416654a6babb,0x387ac8d1970027b2),
    (0xdb2e51bfe9d0696a,0x06997b05fcc0319e),
    (0x88fcf317f22241e2,0x441fece3bdf81f03),
    (0xab3c2fddeeaad25a,0xd527e81cad7626c3),
    (0xd60b3bd56a5586f1,0x8a71e223d8d3b074),
    (0x85c7056562757456,0xf6872d5667844e49),
    (0xa738c6bebb12d16c,0xb428f8ac016561db),
    (0xd106f86e69d785c7,0xe13336d701beba52),
    (0x82a45b450226b39c,0xecc0024661173473),
    (0xa34d721642b06084,0x27f002d7f95d0190),
    (0xcc20ce9bd35c78a5,0x31ec038df7b441f4),
    (0xff290242c83396ce,0x7e67047175a15271),
    (0x9f79a169bd203e41,0x0f0062c6e984d386),
    (0xc75809c42c684dd1,0x52c07b78a3e60868),
    (0xf92e0c3537826145,0xa7709a56ccdf8a82),
    (0x9bbcc7a142b17ccb,0x88a66076400bb691),
    (0xc2abf989935ddbfe,0x6acff893d00ea435),
    (0xf356f7ebf83552fe,0x0583f6b8c4124d43),
    (0x98165af37b2153de,0xc3727a337a8b704a),
    (0xbe1bf1b059e9a8d6,0x744f18c0592e4c5c),
    (0xeda2ee1c7064130c,0x1162def06f79df73),
    (0x9485d4d1c63e8be7,0x8addcb5645ac2ba8),
    (0xb9a74a0637ce2ee1,0x6d953e2bd7173692),
    (0xe8111c87c5c1ba99,0xc8fa8db6ccdd0437),
    (0x910ab1d4db9914a0,0x1d9c9892400a22a2),
    (0xb54d5e4a127f59c8,0x2503beb6d00cab4b),
    (0xe2a0b5dc971f303a,0x2e44ae64840fd61d),
    (0x8da471a9de737e24,0x5ceaecfed289e5d2),
    (0xb10d8e1456105dad,0x7425a83e872c5f47),
    (0xdd50f1996b947518,0xd12f124e28f77719),
    (0x8a5296ffe33cc92f,0x82bd6b70d99aaa6f),
    (0xace73cbfdc0bfb7b,0x636cc64d1001550b),
    (0xd8210befd30efa5a,0x3c47f7e05401aa4e),
    (0x8714a775e3e95c78,0x65acfaec34810a71),
    (0xa8d9d1535ce3b396,0x7f1839a741a14d0d),
    (0xd31045a8341ca07c,0x1ede48111209a050),
    (0x83ea2b892091e44d,0x934aed0aab460432),
    (0xa4e4b66b68b65d60,0xf81da84d5617853f),
    (0xce1de40642e3f4b9,0x36251260ab9d668e),
    (0x80d2ae83e9ce78f3,0xc1d72b7c6b426019),
    (0xa1075a24e4421730,0xb24cf65b8612f81f),
    (0xc94930ae1d529cfc,0xdee033f26797b627),
    (0xfb9b7cd9a4a7443c,0x169840ef017da3b1),
    (0x9d412e0806e88aa5,0x8e1f289560ee864e),
    (0xc491798a08a2ad4e,0xf1a6f2bab92a27e2),
    (0xf5b5d7ec8acb58a2,0xae10af696774b1db),
    (0x9991a6f3d6bf1765,0xacca6da1e0a8ef29),
    (0xbff610b0cc6edd3f,0x17fd090a58d32af3),
    (0xeff394dcff8a948e,0xddfc4b4cef07f5b0),
    (0x95f83d0a1fb69cd9,0x4abdaf101564f98e),
    (0xbb764c4ca7a4440f,0x9d6d1ad41abe37f1),
    (0xea53df5fd18d5513,0x84c86189216dc5ed),
    (0x92746b9be2f8552c,0x32fd3cf5b4e49bb4),
    (0xb7118682dbb66a77,0x3fbc8c33221dc2a1),
    (0xe4d5e82392a40515,0x0fabaf3feaa5334a),
    (0x8f05b1163ba6832d,0x29cb4d87f2a7400e),
    (0xb2c71d5bca9023f8,0x743e20e9ef511012),
    (0xdf78e4b2bd342cf6,0x914da9246b255416),
    (0x8bab8eefb6409c1a,0x1ad089b6c2f7548e),
    (0xae9672aba3d0c320,0xa184ac2473b529b1),
    (0xda3c0f568cc4f3e8,0xc9e5d72d90a2741e),
    (0x8865899617fb1871,0x7e2fa67c7a658892),
    (0xaa7eebfb9df9de8d,0xddbb901b98feeab7),
    (0xd51ea6fa85785631,0x552a74227f3ea565),
    (0x8533285c936b35de,0xd53a88958f87275f),
    (0xa67ff273b8460356,0x8a892abaf368f137),
    (0xd01fef10a657842c,0x2d2b7569b0432d85),
    (0x8213f56a67f6b29b,0x9c3b29620e29fc73),
    (0xa298f2c501f45f42,0x8349f3ba91b47b8f),
    (0xcb3f2f7642717713,0x241c70a936219a73),
    (0xfe0efb53d30dd4d7,0xed238cd383aa0110),
    (0x9ec95d1463e8a506,0xf4363804324a40aa),
    (0xc67bb4597ce2ce48,0xb143c6053edcd0d5),
    (0xf81aa16fdc1b81da,0xdd94b7868e94050a),
    (0x9b10a4e5e9913128,0xca7cf2b4191c8326),
    (0xc1d4ce1f63f57d72,0xfd1c2f611f63a3f0),
    (0xf24a01a73cf2dccf,0xbc633b39673c8cec),
    (0x976e41088617ca01,0xd5be0503e085d813),
    (0xbd49d14aa79dbc82,0x4b2d8644d8a74e18),
    (0xec9c459d51852ba2,0xddf8e7d60ed1219e),
    (0x93e1ab8252f33b45,0xcabb90e5c942b503),
    (0xb8da1662e7b00a17,0x3d6a751f3b936243),
    (0xe7109bfba19c0c9d,0x0cc512670a783ad4),
    (0x906a617d450187e2,0x27fb2b80668b24c5),
    (0xb484f9dc9641e9da,0xb1f9f660802dedf6),
    (0xe1a63853bbd26451,0x5e7873f8a0396973),
    (0x8d07e33455637eb2,0xdb0b487b6423e1e8),
    (0xb049dc016abc5e5f,0x91ce1a9a3d2cda62),
    (0xdc5c5301c56b75f7,0x7641a140cc7810fb),
    (0x89b9b3e11b6329ba,0xa9e904c87fcb0a9d),
    (0xac2820d9623bf429,0x546345fa9fbdcd44),
    (0xd732290fbacaf133,0xa97c177947ad4095),
    (0x867f59a9d4bed6c0,0x49ed8eabcccc485d),
    (0xa81f301449ee8c70,0x5c68f256bfff5a74),
    (0xd226fc195c6a2f8c,0x73832eec6fff3111),
    (0x83585d8fd9c25db7,0xc831fd53c5ff7eab),
    (0xa42e74f3d032f525,0xba3e7ca8b77f5e55),
    (0xcd3a1230c43fb26f,0x28ce1bd2e55f35eb),
    (0x80444b5e7aa7cf85,0x7980d163cf5b81b3),
    (0xa0555e361951c366,0xd7e105bcc332621f),
    (0xc86ab5c39fa63440,0x8dd9472bf3fefaa7),
    (0xfa856334878fc150,0xb14f98f6f0feb951),
    (0x9c935e00d4b9d8d2,0x6ed1bf9a569f33d3),
    (0xc3b8358109e84f07,0x0a862f80ec4700c8),
    (0xf4a642e14c6262c8,0xcd27bb612758c0fa),
    (0x98e7e9cccfbd7dbd,0x8038d51cb897789c),
    (0xbf21e44003acdd2c,0xe0470a63e6bd56c3),
    (0xeeea5d5004981478,0x1858ccfce06cac74),
    (0x95527a5202df0ccb,0x0f37801e0c43ebc8),
    (0xbaa718e68396cffd,0xd30560258f54e6ba),
    (0xe950df20247c83fd,0x47c6b82ef32a2069),
    (0x91d28b7416cdd27e,0x4cdc331d57fa5441),
    (0xb6472e511c81471d,0xe0133fe4adf8e952),
    (0xe3d8f9e563a198e5,0x58180fddd97723a6),
    (0x8e679c2f5e44ff8f,0x570f09eaa7ea7648),
    (0xb201833b35d63f73,0x2cd2cc6551e513da),
    (0xde81e40a034bcf4f,0xf8077f7ea65e58d1),
    (0x8b112e86420f6191,0xfb04afaf27faf782),
    (0xadd57a27d29339f6,0x79c5db9af1f9b563),
    (0xd94ad8b1c7380874,0x18375281ae7822bc),
    (0x87cec76f1c830548,0x8f2293910d0b15b5),
    (0xa9c2794ae3a3c69a,0xb2eb3875504ddb22),
    (0xd433179d9c8cb841,0x5fa60692a46151eb),
    (0x849feec281d7f328,0xdbc7c41ba6bcd333),
    (0xa5c7ea73224deff3,0x12b9b522906c0800),
    (0xcf39e50feae16bef,0xd768226b34870a00),
    (0x81842f29f2cce375,0xe6a1158300d46640),
    (0xa1e53af46f801c53,0x60495ae3c1097fd0),
    (0xca5e89b18b602368,0x385bb19cb14bdfc4),
    (0xfcf62c1dee382c42,0x46729e03dd9ed7b5),
    (0x9e19db92b4e31ba9,0x6c07a2c26a8346d1),
    (0xc5a05277621be293,0xc7098b7305241885),
    (0xf70867153aa2db38,0xb8cbee4fc66d1ea7),
    (0x9a65406d44a5c903,0x737f74f1dc043328),
    (0xc0fe908895cf3b44,0x505f522e53053ff2),
    (0xf13e34aabb430a15,0x647726b9e7c68fef),
    (0x96c6e0eab509e64d,0x5eca783430dc19f5),
    (0xbc789925624c5fe0,0xb67d16413d132072),
    (0xeb96bf6ebadf77d8,0xe41c5bd18c57e88f),
    (0x933e37a534cbaae7,0x8e91b962f7b6f159),
    (0xb80dc58e81fe95a1,0x723627bbb5a4adb0),
    (0xe61136f2227e3b09,0xcec3b1aaa30dd91c),
    (0x8fcac257558ee4e6,0x213a4f0aa5e8a7b1),
    (0xb3bd72ed2af29e1f,0xa988e2cd4f62d19d),
    (0xe0accfa875af45a7,0x93eb1b80a33b8605),
    (0x8c6c01c9498d8b88,0xbc72f130660533c3),
    (0xaf87023b9bf0ee6a,0xeb8fad7c7f8680b4),
    (0xdb68c2ca82ed2a05,0xa67398db9f6820e1),
    (0x892179be91d43a43,0x88083f8943a1148c),
    (0xab69d82e364948d4,0x6a0a4f6b948959b0),
    (0xd6444e39c3db9b09,0x848ce34679abb01c),
    (0x85eab0e41a6940e5,0xf2d80e0c0c0b4e11),
    (0xa7655d1d2103911f,0x6f8e118f0f0e2195),
    (0xd13eb46469447567,0x4b7195f2d2d1a9fb),
];

const GO_FMT_PRINT_RANGES: &[(u32,u32)] = &[
    (0x20,0x7e),
    (0xa1,0xac),
    (0xae,0x377),
    (0x37a,0x37f),
    (0x384,0x38a),
    (0x38c,0x38c),
    (0x38e,0x3a1),
    (0x3a3,0x52f),
    (0x531,0x556),
    (0x559,0x58a),
    (0x58d,0x58f),
    (0x591,0x5c7),
    (0x5d0,0x5ea),
    (0x5ef,0x5f4),
    (0x606,0x61b),
    (0x61d,0x6dc),
    (0x6de,0x70d),
    (0x710,0x74a),
    (0x74d,0x7b1),
    (0x7c0,0x7fa),
    (0x7fd,0x82d),
    (0x830,0x83e),
    (0x840,0x85b),
    (0x85e,0x85e),
    (0x860,0x86a),
    (0x870,0x88e),
    (0x898,0x8e1),
    (0x8e3,0x983),
    (0x985,0x98c),
    (0x98f,0x990),
    (0x993,0x9a8),
    (0x9aa,0x9b0),
    (0x9b2,0x9b2),
    (0x9b6,0x9b9),
    (0x9bc,0x9c4),
    (0x9c7,0x9c8),
    (0x9cb,0x9ce),
    (0x9d7,0x9d7),
    (0x9dc,0x9dd),
    (0x9df,0x9e3),
    (0x9e6,0x9fe),
    (0xa01,0xa03),
    (0xa05,0xa0a),
    (0xa0f,0xa10),
    (0xa13,0xa28),
    (0xa2a,0xa30),
    (0xa32,0xa33),
    (0xa35,0xa36),
    (0xa38,0xa39),
    (0xa3c,0xa3c),
    (0xa3e,0xa42),
    (0xa47,0xa48),
    (0xa4b,0xa4d),
    (0xa51,0xa51),
    (0xa59,0xa5c),
    (0xa5e,0xa5e),
    (0xa66,0xa76),
    (0xa81,0xa83),
    (0xa85,0xa8d),
    (0xa8f,0xa91),
    (0xa93,0xaa8),
    (0xaaa,0xab0),
    (0xab2,0xab3),
    (0xab5,0xab9),
    (0xabc,0xac5),
    (0xac7,0xac9),
    (0xacb,0xacd),
    (0xad0,0xad0),
    (0xae0,0xae3),
    (0xae6,0xaf1),
    (0xaf9,0xaff),
    (0xb01,0xb03),
    (0xb05,0xb0c),
    (0xb0f,0xb10),
    (0xb13,0xb28),
    (0xb2a,0xb30),
    (0xb32,0xb33),
    (0xb35,0xb39),
    (0xb3c,0xb44),
    (0xb47,0xb48),
    (0xb4b,0xb4d),
    (0xb55,0xb57),
    (0xb5c,0xb5d),
    (0xb5f,0xb63),
    (0xb66,0xb77),
    (0xb82,0xb83),
    (0xb85,0xb8a),
    (0xb8e,0xb90),
    (0xb92,0xb95),
    (0xb99,0xb9a),
    (0xb9c,0xb9c),
    (0xb9e,0xb9f),
    (0xba3,0xba4),
    (0xba8,0xbaa),
    (0xbae,0xbb9),
    (0xbbe,0xbc2),
    (0xbc6,0xbc8),
    (0xbca,0xbcd),
    (0xbd0,0xbd0),
    (0xbd7,0xbd7),
    (0xbe6,0xbfa),
    (0xc00,0xc0c),
    (0xc0e,0xc10),
    (0xc12,0xc28),
    (0xc2a,0xc39),
    (0xc3c,0xc44),
    (0xc46,0xc48),
    (0xc4a,0xc4d),
    (0xc55,0xc56),
    (0xc58,0xc5a),
    (0xc5d,0xc5d),
    (0xc60,0xc63),
    (0xc66,0xc6f),
    (0xc77,0xc8c),
    (0xc8e,0xc90),
    (0xc92,0xca8),
    (0xcaa,0xcb3),
    (0xcb5,0xcb9),
    (0xcbc,0xcc4),
    (0xcc6,0xcc8),
    (0xcca,0xccd),
    (0xcd5,0xcd6),
    (0xcdd,0xcde),
    (0xce0,0xce3),
    (0xce6,0xcef),
    (0xcf1,0xcf3),
    (0xd00,0xd0c),
    (0xd0e,0xd10),
    (0xd12,0xd44),
    (0xd46,0xd48),
    (0xd4a,0xd4f),
    (0xd54,0xd63),
    (0xd66,0xd7f),
    (0xd81,0xd83),
    (0xd85,0xd96),
    (0xd9a,0xdb1),
    (0xdb3,0xdbb),
    (0xdbd,0xdbd),
    (0xdc0,0xdc6),
    (0xdca,0xdca),
    (0xdcf,0xdd4),
    (0xdd6,0xdd6),
    (0xdd8,0xddf),
    (0xde6,0xdef),
    (0xdf2,0xdf4),
    (0xe01,0xe3a),
    (0xe3f,0xe5b),
    (0xe81,0xe82),
    (0xe84,0xe84),
    (0xe86,0xe8a),
    (0xe8c,0xea3),
    (0xea5,0xea5),
    (0xea7,0xebd),
    (0xec0,0xec4),
    (0xec6,0xec6),
    (0xec8,0xece),
    (0xed0,0xed9),
    (0xedc,0xedf),
    (0xf00,0xf47),
    (0xf49,0xf6c),
    (0xf71,0xf97),
    (0xf99,0xfbc),
    (0xfbe,0xfcc),
    (0xfce,0xfda),
    (0x1000,0x10c5),
    (0x10c7,0x10c7),
    (0x10cd,0x10cd),
    (0x10d0,0x1248),
    (0x124a,0x124d),
    (0x1250,0x1256),
    (0x1258,0x1258),
    (0x125a,0x125d),
    (0x1260,0x1288),
    (0x128a,0x128d),
    (0x1290,0x12b0),
    (0x12b2,0x12b5),
    (0x12b8,0x12be),
    (0x12c0,0x12c0),
    (0x12c2,0x12c5),
    (0x12c8,0x12d6),
    (0x12d8,0x1310),
    (0x1312,0x1315),
    (0x1318,0x135a),
    (0x135d,0x137c),
    (0x1380,0x1399),
    (0x13a0,0x13f5),
    (0x13f8,0x13fd),
    (0x1400,0x167f),
    (0x1681,0x169c),
    (0x16a0,0x16f8),
    (0x1700,0x1715),
    (0x171f,0x1736),
    (0x1740,0x1753),
    (0x1760,0x176c),
    (0x176e,0x1770),
    (0x1772,0x1773),
    (0x1780,0x17dd),
    (0x17e0,0x17e9),
    (0x17f0,0x17f9),
    (0x1800,0x180d),
    (0x180f,0x1819),
    (0x1820,0x1878),
    (0x1880,0x18aa),
    (0x18b0,0x18f5),
    (0x1900,0x191e),
    (0x1920,0x192b),
    (0x1930,0x193b),
    (0x1940,0x1940),
    (0x1944,0x196d),
    (0x1970,0x1974),
    (0x1980,0x19ab),
    (0x19b0,0x19c9),
    (0x19d0,0x19da),
    (0x19de,0x1a1b),
    (0x1a1e,0x1a5e),
    (0x1a60,0x1a7c),
    (0x1a7f,0x1a89),
    (0x1a90,0x1a99),
    (0x1aa0,0x1aad),
    (0x1ab0,0x1ace),
    (0x1b00,0x1b4c),
    (0x1b50,0x1b7e),
    (0x1b80,0x1bf3),
    (0x1bfc,0x1c37),
    (0x1c3b,0x1c49),
    (0x1c4d,0x1c88),
    (0x1c90,0x1cba),
    (0x1cbd,0x1cc7),
    (0x1cd0,0x1cfa),
    (0x1d00,0x1f15),
    (0x1f18,0x1f1d),
    (0x1f20,0x1f45),
    (0x1f48,0x1f4d),
    (0x1f50,0x1f57),
    (0x1f59,0x1f59),
    (0x1f5b,0x1f5b),
    (0x1f5d,0x1f5d),
    (0x1f5f,0x1f7d),
    (0x1f80,0x1fb4),
    (0x1fb6,0x1fc4),
    (0x1fc6,0x1fd3),
    (0x1fd6,0x1fdb),
    (0x1fdd,0x1fef),
    (0x1ff2,0x1ff4),
    (0x1ff6,0x1ffe),
    (0x2010,0x2027),
    (0x2030,0x205e),
    (0x2070,0x2071),
    (0x2074,0x208e),
    (0x2090,0x209c),
    (0x20a0,0x20c0),
    (0x20d0,0x20f0),
    (0x2100,0x218b),
    (0x2190,0x2426),
    (0x2440,0x244a),
    (0x2460,0x2b73),
    (0x2b76,0x2b95),
    (0x2b97,0x2cf3),
    (0x2cf9,0x2d25),
    (0x2d27,0x2d27),
    (0x2d2d,0x2d2d),
    (0x2d30,0x2d67),
    (0x2d6f,0x2d70),
    (0x2d7f,0x2d96),
    (0x2da0,0x2da6),
    (0x2da8,0x2dae),
    (0x2db0,0x2db6),
    (0x2db8,0x2dbe),
    (0x2dc0,0x2dc6),
    (0x2dc8,0x2dce),
    (0x2dd0,0x2dd6),
    (0x2dd8,0x2dde),
    (0x2de0,0x2e5d),
    (0x2e80,0x2e99),
    (0x2e9b,0x2ef3),
    (0x2f00,0x2fd5),
    (0x2ff0,0x2ffb),
    (0x3001,0x303f),
    (0x3041,0x3096),
    (0x3099,0x30ff),
    (0x3105,0x312f),
    (0x3131,0x318e),
    (0x3190,0x31e3),
    (0x31f0,0x321e),
    (0x3220,0xa48c),
    (0xa490,0xa4c6),
    (0xa4d0,0xa62b),
    (0xa640,0xa6f7),
    (0xa700,0xa7ca),
    (0xa7d0,0xa7d1),
    (0xa7d3,0xa7d3),
    (0xa7d5,0xa7d9),
    (0xa7f2,0xa82c),
    (0xa830,0xa839),
    (0xa840,0xa877),
    (0xa880,0xa8c5),
    (0xa8ce,0xa8d9),
    (0xa8e0,0xa953),
    (0xa95f,0xa97c),
    (0xa980,0xa9cd),
    (0xa9cf,0xa9d9),
    (0xa9de,0xa9fe),
    (0xaa00,0xaa36),
    (0xaa40,0xaa4d),
    (0xaa50,0xaa59),
    (0xaa5c,0xaac2),
    (0xaadb,0xaaf6),
    (0xab01,0xab06),
    (0xab09,0xab0e),
    (0xab11,0xab16),
    (0xab20,0xab26),
    (0xab28,0xab2e),
    (0xab30,0xab6b),
    (0xab70,0xabed),
    (0xabf0,0xabf9),
    (0xac00,0xd7a3),
    (0xd7b0,0xd7c6),
    (0xd7cb,0xd7fb),
    (0xf900,0xfa6d),
    (0xfa70,0xfad9),
    (0xfb00,0xfb06),
    (0xfb13,0xfb17),
    (0xfb1d,0xfb36),
    (0xfb38,0xfb3c),
    (0xfb3e,0xfb3e),
    (0xfb40,0xfb41),
    (0xfb43,0xfb44),
    (0xfb46,0xfbc2),
    (0xfbd3,0xfd8f),
    (0xfd92,0xfdc7),
    (0xfdcf,0xfdcf),
    (0xfdf0,0xfe19),
    (0xfe20,0xfe52),
    (0xfe54,0xfe66),
    (0xfe68,0xfe6b),
    (0xfe70,0xfe74),
    (0xfe76,0xfefc),
    (0xff01,0xffbe),
    (0xffc2,0xffc7),
    (0xffca,0xffcf),
    (0xffd2,0xffd7),
    (0xffda,0xffdc),
    (0xffe0,0xffe6),
    (0xffe8,0xffee),
    (0xfffc,0xfffd),
    (0x10000,0x1000b),
    (0x1000d,0x10026),
    (0x10028,0x1003a),
    (0x1003c,0x1003d),
    (0x1003f,0x1004d),
    (0x10050,0x1005d),
    (0x10080,0x100fa),
    (0x10100,0x10102),
    (0x10107,0x10133),
    (0x10137,0x1018e),
    (0x10190,0x1019c),
    (0x101a0,0x101a0),
    (0x101d0,0x101fd),
    (0x10280,0x1029c),
    (0x102a0,0x102d0),
    (0x102e0,0x102fb),
    (0x10300,0x10323),
    (0x1032d,0x1034a),
    (0x10350,0x1037a),
    (0x10380,0x1039d),
    (0x1039f,0x103c3),
    (0x103c8,0x103d5),
    (0x10400,0x1049d),
    (0x104a0,0x104a9),
    (0x104b0,0x104d3),
    (0x104d8,0x104fb),
    (0x10500,0x10527),
    (0x10530,0x10563),
    (0x1056f,0x1057a),
    (0x1057c,0x1058a),
    (0x1058c,0x10592),
    (0x10594,0x10595),
    (0x10597,0x105a1),
    (0x105a3,0x105b1),
    (0x105b3,0x105b9),
    (0x105bb,0x105bc),
    (0x10600,0x10736),
    (0x10740,0x10755),
    (0x10760,0x10767),
    (0x10780,0x10785),
    (0x10787,0x107b0),
    (0x107b2,0x107ba),
    (0x10800,0x10805),
    (0x10808,0x10808),
    (0x1080a,0x10835),
    (0x10837,0x10838),
    (0x1083c,0x1083c),
    (0x1083f,0x10855),
    (0x10857,0x1089e),
    (0x108a7,0x108af),
    (0x108e0,0x108f2),
    (0x108f4,0x108f5),
    (0x108fb,0x1091b),
    (0x1091f,0x10939),
    (0x1093f,0x1093f),
    (0x10980,0x109b7),
    (0x109bc,0x109cf),
    (0x109d2,0x10a03),
    (0x10a05,0x10a06),
    (0x10a0c,0x10a13),
    (0x10a15,0x10a17),
    (0x10a19,0x10a35),
    (0x10a38,0x10a3a),
    (0x10a3f,0x10a48),
    (0x10a50,0x10a58),
    (0x10a60,0x10a9f),
    (0x10ac0,0x10ae6),
    (0x10aeb,0x10af6),
    (0x10b00,0x10b35),
    (0x10b39,0x10b55),
    (0x10b58,0x10b72),
    (0x10b78,0x10b91),
    (0x10b99,0x10b9c),
    (0x10ba9,0x10baf),
    (0x10c00,0x10c48),
    (0x10c80,0x10cb2),
    (0x10cc0,0x10cf2),
    (0x10cfa,0x10d27),
    (0x10d30,0x10d39),
    (0x10e60,0x10e7e),
    (0x10e80,0x10ea9),
    (0x10eab,0x10ead),
    (0x10eb0,0x10eb1),
    (0x10efd,0x10f27),
    (0x10f30,0x10f59),
    (0x10f70,0x10f89),
    (0x10fb0,0x10fcb),
    (0x10fe0,0x10ff6),
    (0x11000,0x1104d),
    (0x11052,0x11075),
    (0x1107f,0x110bc),
    (0x110be,0x110c2),
    (0x110d0,0x110e8),
    (0x110f0,0x110f9),
    (0x11100,0x11134),
    (0x11136,0x11147),
    (0x11150,0x11176),
    (0x11180,0x111df),
    (0x111e1,0x111f4),
    (0x11200,0x11211),
    (0x11213,0x11241),
    (0x11280,0x11286),
    (0x11288,0x11288),
    (0x1128a,0x1128d),
    (0x1128f,0x1129d),
    (0x1129f,0x112a9),
    (0x112b0,0x112ea),
    (0x112f0,0x112f9),
    (0x11300,0x11303),
    (0x11305,0x1130c),
    (0x1130f,0x11310),
    (0x11313,0x11328),
    (0x1132a,0x11330),
    (0x11332,0x11333),
    (0x11335,0x11339),
    (0x1133b,0x11344),
    (0x11347,0x11348),
    (0x1134b,0x1134d),
    (0x11350,0x11350),
    (0x11357,0x11357),
    (0x1135d,0x11363),
    (0x11366,0x1136c),
    (0x11370,0x11374),
    (0x11400,0x1145b),
    (0x1145d,0x11461),
    (0x11480,0x114c7),
    (0x114d0,0x114d9),
    (0x11580,0x115b5),
    (0x115b8,0x115dd),
    (0x11600,0x11644),
    (0x11650,0x11659),
    (0x11660,0x1166c),
    (0x11680,0x116b9),
    (0x116c0,0x116c9),
    (0x11700,0x1171a),
    (0x1171d,0x1172b),
    (0x11730,0x11746),
    (0x11800,0x1183b),
    (0x118a0,0x118f2),
    (0x118ff,0x11906),
    (0x11909,0x11909),
    (0x1190c,0x11913),
    (0x11915,0x11916),
    (0x11918,0x11935),
    (0x11937,0x11938),
    (0x1193b,0x11946),
    (0x11950,0x11959),
    (0x119a0,0x119a7),
    (0x119aa,0x119d7),
    (0x119da,0x119e4),
    (0x11a00,0x11a47),
    (0x11a50,0x11aa2),
    (0x11ab0,0x11af8),
    (0x11b00,0x11b09),
    (0x11c00,0x11c08),
    (0x11c0a,0x11c36),
    (0x11c38,0x11c45),
    (0x11c50,0x11c6c),
    (0x11c70,0x11c8f),
    (0x11c92,0x11ca7),
    (0x11ca9,0x11cb6),
    (0x11d00,0x11d06),
    (0x11d08,0x11d09),
    (0x11d0b,0x11d36),
    (0x11d3a,0x11d3a),
    (0x11d3c,0x11d3d),
    (0x11d3f,0x11d47),
    (0x11d50,0x11d59),
    (0x11d60,0x11d65),
    (0x11d67,0x11d68),
    (0x11d6a,0x11d8e),
    (0x11d90,0x11d91),
    (0x11d93,0x11d98),
    (0x11da0,0x11da9),
    (0x11ee0,0x11ef8),
    (0x11f00,0x11f10),
    (0x11f12,0x11f3a),
    (0x11f3e,0x11f59),
    (0x11fb0,0x11fb0),
    (0x11fc0,0x11ff1),
    (0x11fff,0x12399),
    (0x12400,0x1246e),
    (0x12470,0x12474),
    (0x12480,0x12543),
    (0x12f90,0x12ff2),
    (0x13000,0x1342f),
    (0x13440,0x13455),
    (0x14400,0x14646),
    (0x16800,0x16a38),
    (0x16a40,0x16a5e),
    (0x16a60,0x16a69),
    (0x16a6e,0x16abe),
    (0x16ac0,0x16ac9),
    (0x16ad0,0x16aed),
    (0x16af0,0x16af5),
    (0x16b00,0x16b45),
    (0x16b50,0x16b59),
    (0x16b5b,0x16b61),
    (0x16b63,0x16b77),
    (0x16b7d,0x16b8f),
    (0x16e40,0x16e9a),
    (0x16f00,0x16f4a),
    (0x16f4f,0x16f87),
    (0x16f8f,0x16f9f),
    (0x16fe0,0x16fe4),
    (0x16ff0,0x16ff1),
    (0x17000,0x187f7),
    (0x18800,0x18cd5),
    (0x18d00,0x18d08),
    (0x1aff0,0x1aff3),
    (0x1aff5,0x1affb),
    (0x1affd,0x1affe),
    (0x1b000,0x1b122),
    (0x1b132,0x1b132),
    (0x1b150,0x1b152),
    (0x1b155,0x1b155),
    (0x1b164,0x1b167),
    (0x1b170,0x1b2fb),
    (0x1bc00,0x1bc6a),
    (0x1bc70,0x1bc7c),
    (0x1bc80,0x1bc88),
    (0x1bc90,0x1bc99),
    (0x1bc9c,0x1bc9f),
    (0x1cf00,0x1cf2d),
    (0x1cf30,0x1cf46),
    (0x1cf50,0x1cfc3),
    (0x1d000,0x1d0f5),
    (0x1d100,0x1d126),
    (0x1d129,0x1d172),
    (0x1d17b,0x1d1ea),
    (0x1d200,0x1d245),
    (0x1d2c0,0x1d2d3),
    (0x1d2e0,0x1d2f3),
    (0x1d300,0x1d356),
    (0x1d360,0x1d378),
    (0x1d400,0x1d454),
    (0x1d456,0x1d49c),
    (0x1d49e,0x1d49f),
    (0x1d4a2,0x1d4a2),
    (0x1d4a5,0x1d4a6),
    (0x1d4a9,0x1d4ac),
    (0x1d4ae,0x1d4b9),
    (0x1d4bb,0x1d4bb),
    (0x1d4bd,0x1d4c3),
    (0x1d4c5,0x1d505),
    (0x1d507,0x1d50a),
    (0x1d50d,0x1d514),
    (0x1d516,0x1d51c),
    (0x1d51e,0x1d539),
    (0x1d53b,0x1d53e),
    (0x1d540,0x1d544),
    (0x1d546,0x1d546),
    (0x1d54a,0x1d550),
    (0x1d552,0x1d6a5),
    (0x1d6a8,0x1d7cb),
    (0x1d7ce,0x1da8b),
    (0x1da9b,0x1da9f),
    (0x1daa1,0x1daaf),
    (0x1df00,0x1df1e),
    (0x1df25,0x1df2a),
    (0x1e000,0x1e006),
    (0x1e008,0x1e018),
    (0x1e01b,0x1e021),
    (0x1e023,0x1e024),
    (0x1e026,0x1e02a),
    (0x1e030,0x1e06d),
    (0x1e08f,0x1e08f),
    (0x1e100,0x1e12c),
    (0x1e130,0x1e13d),
    (0x1e140,0x1e149),
    (0x1e14e,0x1e14f),
    (0x1e290,0x1e2ae),
    (0x1e2c0,0x1e2f9),
    (0x1e2ff,0x1e2ff),
    (0x1e4d0,0x1e4f9),
    (0x1e7e0,0x1e7e6),
    (0x1e7e8,0x1e7eb),
    (0x1e7ed,0x1e7ee),
    (0x1e7f0,0x1e7fe),
    (0x1e800,0x1e8c4),
    (0x1e8c7,0x1e8d6),
    (0x1e900,0x1e94b),
    (0x1e950,0x1e959),
    (0x1e95e,0x1e95f),
    (0x1ec71,0x1ecb4),
    (0x1ed01,0x1ed3d),
    (0x1ee00,0x1ee03),
    (0x1ee05,0x1ee1f),
    (0x1ee21,0x1ee22),
    (0x1ee24,0x1ee24),
    (0x1ee27,0x1ee27),
    (0x1ee29,0x1ee32),
    (0x1ee34,0x1ee37),
    (0x1ee39,0x1ee39),
    (0x1ee3b,0x1ee3b),
    (0x1ee42,0x1ee42),
    (0x1ee47,0x1ee47),
    (0x1ee49,0x1ee49),
    (0x1ee4b,0x1ee4b),
    (0x1ee4d,0x1ee4f),
    (0x1ee51,0x1ee52),
    (0x1ee54,0x1ee54),
    (0x1ee57,0x1ee57),
    (0x1ee59,0x1ee59),
    (0x1ee5b,0x1ee5b),
    (0x1ee5d,0x1ee5d),
    (0x1ee5f,0x1ee5f),
    (0x1ee61,0x1ee62),
    (0x1ee64,0x1ee64),
    (0x1ee67,0x1ee6a),
    (0x1ee6c,0x1ee72),
    (0x1ee74,0x1ee77),
    (0x1ee79,0x1ee7c),
    (0x1ee7e,0x1ee7e),
    (0x1ee80,0x1ee89),
    (0x1ee8b,0x1ee9b),
    (0x1eea1,0x1eea3),
    (0x1eea5,0x1eea9),
    (0x1eeab,0x1eebb),
    (0x1eef0,0x1eef1),
    (0x1f000,0x1f02b),
    (0x1f030,0x1f093),
    (0x1f0a0,0x1f0ae),
    (0x1f0b1,0x1f0bf),
    (0x1f0c1,0x1f0cf),
    (0x1f0d1,0x1f0f5),
    (0x1f100,0x1f1ad),
    (0x1f1e6,0x1f202),
    (0x1f210,0x1f23b),
    (0x1f240,0x1f248),
    (0x1f250,0x1f251),
    (0x1f260,0x1f265),
    (0x1f300,0x1f6d7),
    (0x1f6dc,0x1f6ec),
    (0x1f6f0,0x1f6fc),
    (0x1f700,0x1f776),
    (0x1f77b,0x1f7d9),
    (0x1f7e0,0x1f7eb),
    (0x1f7f0,0x1f7f0),
    (0x1f800,0x1f80b),
    (0x1f810,0x1f847),
    (0x1f850,0x1f859),
    (0x1f860,0x1f887),
    (0x1f890,0x1f8ad),
    (0x1f8b0,0x1f8b1),
    (0x1f900,0x1fa53),
    (0x1fa60,0x1fa6d),
    (0x1fa70,0x1fa7c),
    (0x1fa80,0x1fa88),
    (0x1fa90,0x1fabd),
    (0x1fabf,0x1fac5),
    (0x1face,0x1fadb),
    (0x1fae0,0x1fae8),
    (0x1faf0,0x1faf8),
    (0x1fb00,0x1fb92),
    (0x1fb94,0x1fbca),
    (0x1fbf0,0x1fbf9),
    (0x20000,0x2a6df),
    (0x2a700,0x2b739),
    (0x2b740,0x2b81d),
    (0x2b820,0x2cea1),
    (0x2ceb0,0x2ebe0),
    (0x2f800,0x2fa1d),
    (0x30000,0x3134a),
    (0x31350,0x323af),
    (0xe0100,0xe01ef),
];
