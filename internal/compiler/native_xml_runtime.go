package compiler

const nativeXMLRuntime = `
// A closed typed record schema. The compiler proved tag identities and
// that decode consumes an unmodified MarshalIndent result, not external XML.
#[derive(Clone, Debug, Default, PartialEq, Eq)]
pub struct Record {
    pub id: i64,
    pub text: Vec<u8>,
    pub repeated: Vec<Vec<u8>>,
}

pub struct Schema {
    pub root: &'static str,
    pub attribute: &'static str,
    pub child: &'static str,
    pub repeated: &'static str,
}

pub struct Layout<'a> {
    pub prefix: &'a [u8],
    pub indent: &'a [u8],
}

fn literal(bytes: &mut Vec<u8>, s: &str) { bytes.extend_from_slice(s.as_bytes()); }

fn line(bytes: &mut Vec<u8>, style: &Layout<'_>, depth: usize) {
    if style.prefix.is_empty() && style.indent.is_empty() { return; }
    if !bytes.is_empty() { bytes.push(b'\n'); }
    bytes.extend_from_slice(style.prefix);
    for _ in 0..depth { bytes.extend_from_slice(style.indent); }
}

fn starts(bytes: &mut Vec<u8>, tag: &str) {
    bytes.push(b'<');
    literal(bytes,tag);
}
fn open(bytes: &mut Vec<u8>, tag: &str) { starts(bytes,tag); bytes.push(b'>'); }
fn close(bytes: &mut Vec<u8>, tag: &str) {
    bytes.extend_from_slice(b"</"); literal(bytes,tag); bytes.push(b'>');
}

fn xml_char(c: char) -> bool {
    matches!(c as u32, 0x9 | 0xA | 0xD | 0x20..=0xD7FF | 0xE000..=0xFFFD | 0x10000..=0x10FFFF)
}

fn escape(bytes: &mut Vec<u8>, input: &[u8]) {
    let mut i=0;
    while i<input.len() {
        let byte=input[i];
        let width=match byte {
            0x00..=0x7f => 1,
            0xc2..=0xdf => 2,
            0xe0..=0xef => 3,
            0xf0..=0xf4 => 4,
            _ => 0,
        };
        let scalar=if width>0 && i+width<=input.len() {
            std::str::from_utf8(&input[i..i+width]).ok().and_then(|s|s.chars().next())
        } else { None };
        let Some(scalar)=scalar else {
            bytes.extend_from_slice("\u{fffd}".as_bytes());
            i+=1;
            continue;
        };
        match scalar {
            '"' => bytes.extend_from_slice(b"&#34;"),
            '\'' => bytes.extend_from_slice(b"&#39;"),
            '&' => bytes.extend_from_slice(b"&amp;"),
            '<' => bytes.extend_from_slice(b"&lt;"),
            '>' => bytes.extend_from_slice(b"&gt;"),
            '\t' => bytes.extend_from_slice(b"&#x9;"),
            '\n' => bytes.extend_from_slice(b"&#xA;"),
            '\r' => bytes.extend_from_slice(b"&#xD;"),
            c if xml_char(c) => bytes.extend_from_slice(&input[i..i+width]),
            _ => bytes.extend_from_slice("\u{fffd}".as_bytes()),
        };
        i+=width;
    }
}

fn add_text(bytes: &mut Vec<u8>, tag: &str, value: &[u8], style: &Layout<'_>, depth: usize) {
    line(bytes,style,depth); open(bytes,tag); escape(bytes,value); close(bytes,tag);
}

fn add_record(bytes: &mut Vec<u8>, s: &Schema, r: &Record, style: &Layout<'_>, depth: usize) {
    line(bytes,style,depth);
    starts(bytes,s.root);
    bytes.push(b' ');
    literal(bytes,s.attribute);
    bytes.extend_from_slice(b"=\"");
    use std::io::Write as _;
    write!(bytes,"{}",r.id).expect("vector write");
    bytes.extend_from_slice(b"\">");
    add_text(bytes,s.child,&r.text,style,depth+1);
    for row in &r.repeated { add_text(bytes,s.repeated,row,style,depth+1); }
    line(bytes,style,depth); close(bytes,s.root);
}

pub fn marshal(s: &Schema, r: &Record, style: &Layout<'_>) -> Vec<u8> {
    let mut result=Vec::new();
    add_record(&mut result,s,r,style,0);
    result
}

// Nonempty record slice and intermediate path are source-proved.
pub fn marshal_path(wrapper: &str, path: &[&str], s: &Schema, records: &[&Record], style: &Layout<'_>) -> Vec<u8> {
    assert!(!records.is_empty());
    let mut result=Vec::new();
    line(&mut result,style,0); open(&mut result,wrapper);
    for (i,parent) in path.iter().enumerate() {
        line(&mut result,style,i+1); open(&mut result,parent);
    }
    for &r in records { add_record(&mut result,s,r,style,path.len()+1); }
    for (i,parent) in path.iter().enumerate().rev() {
        line(&mut result,style,i+1); close(&mut result,parent);
    }
    line(&mut result,style,0); close(&mut result,wrapper);
    result
}

fn consume(input: &mut &[u8], text: &[u8]) -> Option<()> {
    *input=input.strip_prefix(text)?;
    Some(())
}

fn consume_line(input: &mut &[u8], style: &Layout<'_>, depth: usize, top: bool) -> Option<()> {
    if style.prefix.is_empty() && style.indent.is_empty() { return Some(()); }
    if !top { consume(input,b"\n")?; }
    consume(input,style.prefix)?;
    for _ in 0..depth { consume(input,style.indent)?; }
    Some(())
}

fn take_until<'a>(input: &mut &'a [u8], delimiter: u8) -> Option<&'a [u8]> {
    let i=input.iter().position(|&x|x==delimiter)?;
    let (left,right)=input.split_at(i);
    *input=right;
    Some(left)
}

fn unescape(mut data: &[u8]) -> Option<Vec<u8>> {
    let mut result=Vec::with_capacity(data.len());
    while let Some((&first,rest))=data.split_first() {
        if first!=b'&' {
            result.push(first);
            data=rest;
            continue;
        }
        let end=data.iter().position(|&x|x==b';')?;
        result.push(match &data[..=end] {
            b"&#34;" => b'"', b"&#39;" => b'\'', b"&amp;" => b'&',
            b"&lt;" => b'<', b"&gt;" => b'>', b"&#x9;" => b'\t',
            b"&#xA;" => b'\n', b"&#xD;" => b'\r',
            _ => return None,
        });
        data=&data[end+1..];
    }
    Some(result)
}

fn read_text(input: &mut &[u8], tag: &str) -> Option<Vec<u8>> {
    consume(input,b"<")?;
    consume(input,tag.as_bytes())?;
    consume(input,b">")?;
    let text=unescape(take_until(input,b'<')?)?;
    consume(input,b"</")?;
    consume(input,tag.as_bytes())?;
    consume(input,b">")?;
    Some(text)
}

// This consumes emitted XML bytes, including escaping. It does not preserve
// reference identity or copy the encoder's original fields back into Go data.
pub fn unmarshal_own(s: &Schema, mut bytes: &[u8], style: &Layout<'_>) -> Option<Record> {
    consume_line(&mut bytes,style,0,true)?;
    consume(&mut bytes,b"<")?; consume(&mut bytes,s.root.as_bytes())?;
    consume(&mut bytes,b" ")?; consume(&mut bytes,s.attribute.as_bytes())?;
    consume(&mut bytes,b"=\"")?;
    let id=std::str::from_utf8(take_until(&mut bytes,b'"')?).ok()?.parse().ok()?;
    consume(&mut bytes,b"\">")?;
    consume_line(&mut bytes,style,1,false)?;
    let text=read_text(&mut bytes,s.child)?;
    let mut repeated=Vec::new();
    loop {
        let mut probe=bytes;
        if consume_line(&mut probe,style,1,false).is_none() { break; }
        let head=b"<";
        let Some(after_lt)=probe.strip_prefix(head) else { break; };
        let Some(after_name)=after_lt.strip_prefix(s.repeated.as_bytes()) else { break; };
        if !after_name.starts_with(b">") { break; }
        repeated.push(read_text(&mut probe,s.repeated)?);
        bytes=probe;
    }
    consume_line(&mut bytes,style,0,false)?;
    consume(&mut bytes,b"</")?; consume(&mut bytes,s.root.as_bytes())?;
    consume(&mut bytes,b">")?;
    if !bytes.is_empty() { return None; }
    Some(Record{id,text,repeated})
}

pub fn describe(r: &Record, literals: &[&[u8]], fields: &[u8]) -> Vec<u8> {
    assert_eq!(literals.len(),fields.len()+1);
    let mut result=Vec::new();
    use std::io::Write as _;
    for (i,&field) in fields.iter().enumerate() {
        result.extend_from_slice(literals[i]);
        match field {
            0 => write!(&mut result,"{}",r.id).expect("vector write"),
            1 => result.extend_from_slice(&r.text),
            2 => {
                result.push(b'[');
                for (j,line) in r.repeated.iter().enumerate() {
                    if j!=0 {result.push(b' ');}
                    result.extend_from_slice(line);
                }
                result.push(b']');
            }
            _ => unreachable!("compiler proved field from closed XML record"),
        }
    }
    result.extend_from_slice(literals[fields.len()]);
    result
}

pub fn print(bytes: &[u8]) {
    use std::io::Write as _;
    let mut line=bytes.to_vec();
    line.push(b'\n');
    let mut out=std::io::stdout().lock();
    let _=out.write_all(&line);
    let _=out.flush();
}

pub fn print_with_header(bytes: &[u8], prefix: &[u8]) {
    let mut line=prefix.to_vec();
    line.extend_from_slice(bytes);
    print(&line);
}

#[cfg(test)]
mod tests {
    use super::*;
    const S: Schema=Schema{root:"entry",attribute:"num",child:"value",repeated:"origin"};

    #[test]
    fn reads_bytes_not_the_input_object() {
        let style=Layout{prefix:b" ",indent:b"  "};
        let record=Record{id:-7,text:b"a<&\xff\0\t".to_vec(),repeated:vec![b"one".to_vec(),b"".to_vec()]};
        let xml=marshal(&S,&record,&style);
        assert_eq!(xml,b" <entry num=\"-7\">\n   <value>a&lt;&amp;\xef\xbf\xbd\xef\xbf\xbd&#x9;</value>\n   <origin>one</origin>\n   <origin></origin>\n </entry>");
        let restored=unmarshal_own(&S,&xml,&style).unwrap();
        assert_eq!(restored,Record{id:-7,text:b"a<&\xef\xbf\xbd\xef\xbf\xbd\t".to_vec(),repeated:record.repeated});
        let xml=xml.windows(3).position(|x|x==b"one").map(|i|{
            let mut new=xml.clone();new[i..i+3].copy_from_slice(b"two");new
        }).unwrap();
        assert_eq!(unmarshal_own(&S,&xml,&style).unwrap().repeated[0],b"two");
    }

    #[test]
    fn path_wraps_live_distinct_values() {
        let style=Layout{prefix:b"",indent:b""};
        let a=Record{id:1,text:b"a".to_vec(),repeated:vec![]};
        let b=Record{id:2,text:b"b".to_vec(),repeated:vec![b"<".to_vec()]};
        assert_eq!(marshal_path("root",&["parent","child"],&S,&[&a,&b],&style),
            b"<root><parent><child><entry num=\"1\"><value>a</value></entry><entry num=\"2\"><value>b</value><origin>&lt;</origin></entry></child></parent></root>");
        assert_eq!(unmarshal_own(&S,&marshal(&S,&a,&style),&style),Some(a));
    }
}
`
