// Pinned ordinary Go1.26.3 flag + base-0 int semantics, for typed closed commands.
// Derived from Go flag/flag.go and internal/strconv/{atoi,atob}.go; Go BSD notice.
#[cfg(not(all(target_os = "linux", target_arch = "x86_64")))]
compile_error!("closed stock flag requires Linux x86_64");
use crate::go_string::{go_quote, Str};
use std::io::Write;
use std::os::unix::ffi::OsStringExt;

pub(crate) fn argv() -> Vec<Vec<u8>> {
    std::env::args_os().map(|a| a.into_vec()).collect()
}

pub(crate) fn exit(status: i32) -> ! {
    let _ = std::io::stdout().flush();
    let _ = std::io::stderr().flush();
    std::process::exit(status)
}

pub(crate) fn line(parts: &[Vec<u8>]) {
    let mut stdout = std::io::stdout().lock();
    for (i, part) in parts.iter().enumerate() {
        if i != 0 { let _ = stdout.write_all(b" "); }
        let _ = stdout.write_all(part);
    }
    let _ = stdout.write_all(b"\n");
    let _ = stdout.flush();
}

fn quote(bytes: &[u8]) -> Vec<u8> { go_quote(&Str::new(bytes)) }
const PARSE: &[u8] = b"parse error";
const RANGE: &[u8] = b"value out of range";

fn parse_int(mut text: &[u8]) -> Result<i64, &'static [u8]> {
    let negative = text.first() == Some(&b'-');
    if text.first().is_some_and(|c| matches!(*c, b'+' | b'-')) { text = &text[1..]; }
    if text.is_empty() { return Err(PARSE); }

    let mut base = 10u64;
    let mut digits = text;
    let mut explicit = false;
    if text[0] == b'0' {
        base = 8;
        digits = &text[1..];
        if text.len() >= 3 {
            match text[1].to_ascii_lowercase() {
                b'b' => { base = 2; explicit = true; }
                b'o' => { base = 8; explicit = true; }
                b'x' => { base = 16; explicit = true; }
                _ => {}
            }
            if explicit { digits = &text[2..]; }
        }
    }

    let mut value = 0u64;
    let mut underscored = false;
    for &byte in digits {
        let d = match byte.to_ascii_lowercase() {
            b'_' => { underscored = true; continue; }
            x @ b'0'..=b'9' => u64::from(x - b'0'),
            x @ b'a'..=b'z' => u64::from(x - b'a') + 10,
            _ => return Err(PARSE),
        };
        if d >= base { return Err(PARSE); }
        // Stock unsigned overflow is detected at the current digit, before
        // processing any later invalid character or underscore placement.
        value = value.checked_mul(base).and_then(|x| x.checked_add(d)).ok_or(RANGE)?;
    }
    if underscored {
        let (sequence, mut prior_digit) = if explicit { (digits, true) } else { (text, false) };
        for &byte in sequence {
            if byte == b'_' {
                if !prior_digit { return Err(PARSE); }
                prior_digit = false;
            } else {
                // All non-underscore symbols were already checked as digits.
                prior_digit = true;
            }
        }
        if !prior_digit { return Err(PARSE); }
    }

    const MIN_MAG: u64 = 1 << 63;
    if !negative && value >= MIN_MAG || negative && value > MIN_MAG { return Err(RANGE); }
    Ok(if negative { (value as i64).wrapping_neg() } else { value as i64 })
}

#[derive(Clone)]
pub(crate) enum Value {
    String(Vec<u8>),
    Int(i64),
    Bool(bool),
}
impl Value {
    fn render(&self) -> Vec<u8> {
        match self {
            Self::String(s) => s.clone(),
            Self::Int(i) => i.to_string().into_bytes(),
            Self::Bool(v) => v.to_string().into_bytes(),
        }
    }
    fn type_name(&self) -> &'static [u8] {
        match self { Self::String(_) => b"string", Self::Int(_) => b"int", Self::Bool(_) => b"" }
    }
    fn default_text(&self) -> Option<Vec<u8>> {
        match self {
            Self::String(s) if s.is_empty() => None,
            Self::String(s) => Some(quote(s)),
            Self::Int(0) | Self::Bool(false) => None,
            _ => Some(self.render()),
        }
    }
    fn set(&mut self, raw: &[u8]) -> Result<(), &'static [u8]> {
        match self {
            Self::String(s) => { *s = raw.to_vec(); }
            Self::Int(i) => { *i = parse_int(raw)?; }
            Self::Bool(v) => {
                *v = match raw {
                    b"1" | b"t" | b"T" | b"true" | b"TRUE" | b"True" => true,
                    b"0" | b"f" | b"F" | b"false" | b"FALSE" | b"False" => false,
                    _ => return Err(PARSE),
                };
            }
        }
        Ok(())
    }
}

struct Entry {
    name: &'static [u8],
    help: &'static [u8],
    default: Value,
    value: Value,
}

pub(crate) struct Set {
    label: Vec<u8>,
    global: bool,
    definitions: Vec<Entry>,
    tail: Vec<Vec<u8>>,
}

impl Set {
    pub(crate) fn global(argv: &[Vec<u8>]) -> Self {
        Self { global: true, label: argv[0].clone(), definitions: Vec::new(), tail: Vec::new() }
    }
    pub(crate) fn local(label: &[u8]) -> Self {
        Self { global: false, label: label.to_vec(), definitions: Vec::new(), tail: Vec::new() }
    }
    pub(crate) fn add(&mut self, name: &'static [u8], help: &'static [u8], value: Value) {
        self.definitions.push(Entry { name, help, default: value.clone(), value });
    }
    pub(crate) fn value(&self, index: usize) -> Vec<u8> { self.definitions[index].value.render() }
    pub(crate) fn render_tail(&self) -> Vec<u8> {
        let mut out = vec![b'['];
        for (i, value) in self.tail.iter().enumerate() {
            if i != 0 { out.push(b' '); }
            out.extend_from_slice(value);
        }
        out.push(b']');
        out
    }

    fn usage(&self, err: Option<&[u8]>) -> ! {
        let mut output = Vec::new();
        if let Some(msg) = err {
            output.extend_from_slice(msg);
            output.push(b'\n');
        }
        if !self.global && self.label.is_empty() {
            output.extend_from_slice(b"Usage:\n");
        } else {
            output.extend_from_slice(b"Usage of ");
            output.extend_from_slice(&self.label);
            output.extend_from_slice(b":\n");
        }
        let mut by_name: Vec<_> = self.definitions.iter().collect();
        by_name.sort_by(|a, b| a.name.cmp(b.name));
        for entry in by_name {
            let start = output.len();
            output.extend_from_slice(b"  -");
            output.extend_from_slice(entry.name);
            let help = entry.help;
            let quoted = help.iter().position(|&c| c == 96).and_then(|i| {
                help[i + 1..].iter().position(|&c| c == 96).map(|j| (i, i + 1 + j))
            });
            let parameter = if let Some((i,j)) = quoted { &help[i+1..j] } else { entry.default.type_name() };
            if !parameter.is_empty() {
                output.push(b' ');
                output.extend_from_slice(parameter);
            }
            output.extend_from_slice(if output.len() - start <= 4 { b"\t" } else { b"\n    \t" });
            for (i,&c) in help.iter().enumerate() {
                if quoted.is_some_and(|(a,b)| i==a || i==b) { continue; }
                if c==b'\n' {
                    output.extend_from_slice(b"\n    \t");
                } else { output.push(c); }
            }
            if let Some(default) = entry.default.default_text() {
                output.extend_from_slice(b" (default ");
                output.extend_from_slice(&default);
                output.push(b')');
            }
            output.push(b'\n');
        }
        let _ = std::io::stderr().lock().write_all(&output);
        exit(if err.is_none() { 0 } else { 2 })
    }

    pub(crate) fn parse(&mut self, args: &[Vec<u8>]) {
        let mut i = 0;
        while let Some(token) = args.get(i) {
            if token.len() < 2 || token[0] != b'-' { break; }
            if token.as_slice() == b"--" { i += 1; break; }
            let contents = &token[if token[1] == b'-' { 2 } else { 1 }..];
            if contents.first().is_none_or(|&c| c == b'-' || c == b'=') {
                self.usage(Some(&[&b"bad flag syntax: "[..], token].concat()));
            }
            i += 1;
            let eq = contents.iter().position(|&c| c == b'=');
            let name = &contents[..eq.unwrap_or(contents.len())];
            let Some(slot) = self.definitions.iter().position(|f| f.name==name) else {
                if matches!(name,b"h"|b"help") { self.usage(None); }
                self.usage(Some(&[&b"flag provided but not defined: -"[..],name].concat()));
            };
            let boolean = matches!(&self.definitions[slot].value, Value::Bool(_));
            let raw: &[u8] = if let Some(at) = eq {
                &contents[at+1..]
            } else if boolean {
                b"true"
            } else {
                let Some(value) = args.get(i) else {
                    self.usage(Some(&[&b"flag needs an argument: -"[..],name].concat()));
                };
                i += 1;
                value
            };
            if let Err(err) = self.definitions[slot].value.set(raw) {
                let q = quote(raw);
                let pre: &[u8] = if boolean { b"invalid boolean value " } else { b"invalid value " };
                let marker: &[u8] = if boolean { b" for -" } else { b" for flag -" };
                self.usage(Some(&[pre,&q,marker,name,b": ",err].concat()));
            }
        }
        self.tail = args[i..].to_vec();
    }
}
