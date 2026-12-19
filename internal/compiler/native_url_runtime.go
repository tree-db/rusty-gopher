package compiler

const nativeURLRuntime = `
// Pure byte utilities. No calls open sockets or resolve names.
use std::collections::BTreeMap;
use std::io::Write;

pub type Values = BTreeMap<Vec<u8>, Vec<Vec<u8>>>;

pub fn require_default_query_profile() {
    let Some(raw) = std::env::var_os("GODEBUG") else { return; };
    let is_default = raw.as_encoded_bytes().split(|&c| c==b',')
        .filter_map(|item| {
            let at=item.iter().position(|&c| c==b'=')?;
            (&item[..at]==b"urlmaxqueryparams").then_some(&item[at+1..])
        })
        .next_back().is_none_or(|value| value.is_empty());
    if !is_default {
        eprintln!("unsupported Go URL query limit override; use stock Go1.26.3 URL defaults");
        std::process::exit(2);
    }
}

// Error is deliberately unobserved by the typed caller. On every Go
// SplitHostPort error, both returned substrings are empty.
pub fn split_host_port(input: &[u8]) -> (&[u8], &[u8]) {
    let Some(i) = input.iter().rposition(|&c| c == b':') else { return (b"", b""); };
    let (host, j, k) = if input.first() == Some(&b'[') {
        let Some(end) = input.iter().position(|&c| c == b']') else { return (b"", b""); };
        if end + 1 != i { return (b"", b""); }
        (&input[1..end], 1, end + 1)
    } else {
        if input[..i].contains(&b':') { return (b"", b""); }
        (&input[..i], 0, 0)
    };
    if input[j..].contains(&b'[') || input[k..].contains(&b']') { return (b"", b""); }
    (host, &input[i+1..])
}

fn hex(c: u8) -> Option<u8> {
    match c {
        b'0'..=b'9' => Some(c-b'0'),
        b'a'..=b'f' => Some(c-b'a'+10),
        b'A'..=b'F' => Some(c-b'A'+10),
        _ => None,
    }
}

fn decode_query(input: &[u8]) -> Option<Vec<u8>> {
    let mut out=Vec::with_capacity(input.len());
    let mut i=0;
    while i<input.len() {
        match input[i] {
            b'+' => out.push(b' '),
            b'%' => {
                let hi=hex(*input.get(i+1)?)?;
                let lo=hex(*input.get(i+2)?)?;
                out.push((hi<<4)|lo);
                i+=2;
            }
            byte => out.push(byte),
        }
        i+=1;
    }
    Some(out)
}

// The translator proved a bounded known raw query and the ordinary
// stock-Go profile. Invalid segments are discarded independently.
pub fn parse_query(raw: &[u8]) -> Values {
    let mut map=Values::new();
    for whole in raw.split(|&c| c==b'&') {
        if whole.is_empty() || whole.contains(&b';') { continue; }
        let i=whole.iter().position(|&c| c==b'=').unwrap_or(whole.len());
        let val=if i==whole.len() { &[][..] } else { &whole[i+1..] };
        if let (Some(k),Some(v))=(decode_query(&whole[..i]),decode_query(val)) {
            map.entry(k).or_default().push(v);
        }
    }
    map
}

pub fn write_line(line: &[u8]) {
    let mut output=std::io::stdout().lock();
    let _=output.write_all(line);
    let _=output.write_all(b"\n");
    let _=output.flush();
}

fn map_bytes(map: &Values) -> Vec<u8> {
    let mut output=b"map[".to_vec();
    for (i,(key,values)) in map.iter().enumerate() {
        if i!=0 { output.push(b' '); }
        output.extend_from_slice(key);
        output.extend_from_slice(b":[");
        for (j,v) in values.iter().enumerate() {
            if j!=0 { output.push(b' '); }
            output.extend_from_slice(v);
        }
        output.push(b']');
    }
    output.push(b']');
    output
}

pub fn write_values(map: &Values) {
    write_line(&map_bytes(map));
}

pub fn value_at<'a>(map: &'a Values, key: &[u8], slot: usize) -> &'a [u8] {
    // Actual stock lexical decoding runs above. The typed compiler checked
    // this key/index on the same fixed raw bytes before accepting the graph.
    &map[key][slot]
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn split_respects_brackets_empty_port_and_errors() {
        assert_eq!(split_host_port(b"[fe80::1%zone]:5555"), (&b"fe80::1%zone"[..],&b"5555"[..]));
        assert_eq!(split_host_port(b"example:"), (&b"example"[..],&b""[..]));
        assert_eq!(split_host_port(b"[::1]"), (&b""[..],&b""[..]));
        assert_eq!(split_host_port(b"::1:90"), (&b""[..],&b""[..]));
        assert_eq!(split_host_port(b"test:4]"), (&b""[..],&b""[..]));
    }

    #[test]
    fn query_preserves_duplicate_order_and_raw_bytes() {
        let map=parse_query(b"k=one&k=two&space+key=a+b&raw=%FF&bad=%ZZ&drop;x=y&encoded=%3B&bare");
        assert_eq!(value_at(&map,b"k",1),b"two");
        assert_eq!(value_at(&map,b"raw",0),b"\xff");
        assert_eq!(map_bytes(&map),b"map[bare:[] encoded:[;] k:[one two] raw:[\xff] space key:[a b]]");
        assert_eq!(map_bytes(&parse_query(b"&&=x&=&bare=")),b"map[:[x ] bare:[]]");
    }
}
`
