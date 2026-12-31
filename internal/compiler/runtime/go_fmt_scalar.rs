//! Reusable scalar Go fmt semantics. Typed IR validates the supported
//! directives and actual dynamic argument domain before emission. The
//! generated program owns literal pieces and typed format specifications,
//! not a per-source formatter and not Rust Debug/Display substitutions.
//! Raw Go strings retain their bytes, including malformed UTF-8.

use crate::go_interface::{FormatFault, FmtText, InterfaceValue, ScalarAtom};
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
    pub fn bare_pointer_address(self)->bool{self.verb==b'p'&&self.flags==0&&self.width.is_none()&&self.precision.is_none()}
    pub fn quoted_string_slice(self)->bool{self.verb==b'q'&&self.flags==0&&self.width.is_none()&&self.precision.is_none()}
    pub fn raw_string_slice(self)->bool{self.verb==b's'&&self.flags==0&&self.width.is_none()&&self.precision.is_none()}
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
// Stock Go fmtComplex formats each component using the exact float
// width and forces a sign on the imaginary part. No modifier or
// aggregate or syntax complex formatter is admitted here. Bare %v
// is exactly the existing shortest %g component representation.
fn complex_floating(real:f64,imag:f64,size:u8,spec:Spec)->Result<Vec<u8>,ScalarFormatFault>{
    if spec.flags!=0||spec.width.is_some()||spec.precision.is_some()||
        !matches!(spec.verb,b'v'|b'f'|b'F'|b'e'|b'E'|b'g'|b'G'){return Err(ScalarFormatFault::Unsupported);}
    let re=floating(real,size,spec)?;
    let im=floating(imag,size,Spec{flags:PLUS,..spec})?;
    let mut out=Vec::with_capacity(re.len()+im.len()+3);
    out.push(b'(');out.extend(re);out.extend(im);out.extend_from_slice(b"i)");Ok(out)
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
        ScalarAtom::Complex64(re,im)=>complex_floating(re as f64,im as f64,32,spec),
        ScalarAtom::Complex128(re,im)=>complex_floating(re,im,64,spec),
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
    // Go handles %p before custom formatting methods. Only the exact
    // concrete typed pointer diagnostic demand installs this branch.
    if spec.verb==b'p'{
        if !spec.bare_pointer_address(){return Err(ScalarFormatFault::Unsupported);}
        return value.aggregate_render(spec).unwrap_or(Err(ScalarFormatFault::Unsupported));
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
        return match value.fmt_text(keys.error,keys.stringer,keys.formatter,spec.verb)?{
            FmtText::Normal(text)=>render_text(&text,scalar_spec),
            FmtText::Diagnostic(bytes)=>Ok(bytes),
        };
    }
    if let Some(atom)=value.scalar_atom(){
        // Pinned Go fmtString's default badVerb calls ordinary %v
        // on the same sampled predeclared string. Preserve raw bytes.
        if scalar_spec.flags==0&&scalar_spec.width.is_none()&&scalar_spec.precision.is_none()&&
            matches!(scalar_spec.verb,b't'|b'b'|b'd'|b'o'|b'O'|b'c'|b'U'|b'f'|b'F'|b'e'|b'E'|b'g'|b'G')&&
            value.dynamic_type().is_some_and(|t|t.name=="string"){
            if let ScalarAtom::Text(ref bytes)=atom{
                let mut out=b"%!".to_vec();
                out.push(scalar_spec.verb);
                out.extend_from_slice(b"(string=");
                out.extend_from_slice(bytes);
                out.push(b')');
                return Ok(out);
            }
        }
        // Go's fmtInteger bad-verb fallback writes the same sampled int
        // in ordinary signed decimal, including the minimum machine int.
        // The checked planner admits only exact predeclared int and bare
        // floating directives; do not generalize via the Rust atom alone.
        if scalar_spec.flags==0&&scalar_spec.width.is_none()&&scalar_spec.precision.is_none()&&
            matches!(scalar_spec.verb,b'f'|b'F'|b'e'|b'E'|b'g'|b'G')&&
            value.dynamic_type().is_some_and(|t|t.name=="int"){
            if let ScalarAtom::Signed(n)=&atom{
                let mut out=b"%!".to_vec();
                out.push(scalar_spec.verb);
                out.extend_from_slice(b"(int=");
                out.extend(integer(*n as u64,true,Spec{verb:b'd',flags:0,width:None,precision:None})?);
                out.push(b')');
                return Ok(out);
            }
        }
        return render_atom(atom,scalar_spec);
    }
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

// One visible element of the checked unnamed []string plain %q
// descriptor. Use Go's existing raw-string quote/escape implementation;
// no width, flags, recursive container or named-element mode is granted.
pub fn aggregate_quoted_string(bytes:&[u8],spec:Spec)->Result<Vec<u8>,ScalarFormatFault>{
    if !spec.quoted_string_slice(){return Err(ScalarFormatFault::Unsupported);}
    Ok(quote_string(bytes,spec))
}

// One visible element of the same checked unnamed []string descriptor
// under bare %s. Raw bytes (including invalid UTF-8 and NUL) go through
// the existing scalar text formatter; no modifier is authorized here.
pub fn aggregate_raw_string(bytes:&[u8],spec:Spec)->Result<Vec<u8>,ScalarFormatFault>{
    if !spec.raw_string_slice(){return Err(ScalarFormatFault::Unsupported);}
    render_text(bytes,spec)
}

// One visible element of the checked unnamed []int bare %d formatter.
// The existing bare decimal predicate and signed scalar integer
// implementation keep negative values (including i64::MIN) exact.
pub fn aggregate_signed_decimal(value:i64,spec:Spec)->Result<Vec<u8>,ScalarFormatFault>{
    if !spec.byte_decimal(){return Err(ScalarFormatFault::Unsupported);}
    integer(value as u64,true,spec)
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
