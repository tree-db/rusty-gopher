use crate::go_error::{GoError, Value as GoErrorValue};
use crate::go_slice::Slice;
use crate::go_string::{go_quote, Str};
use std::io::Write;

pub(crate) enum Value {
    Nil,
    Number(&'static str, i128),
    Bool(bool),
    Text(Str),
    Bytes(Slice<u8>),
    Error(GoErrorValue),
}
impl Value {
    pub(crate) fn from_error(error: GoError) -> Self {
        error.map_or(Self::Nil, Self::Error)
    }
}
pub(crate) fn equal(left: &Value, right: &Value) -> bool {
    use Value::*;
    match (left, right) {
        (Nil, Nil) => true,
        (Number(lt, l), Number(rt, r)) => lt == rt && l == r,
        (Bool(l), Bool(r)) => l == r,
        (Text(l), Text(r)) => l == r,
        (Error(l), Error(r)) => l.same(r),
        (Bytes(_), Bytes(_)) => panic!("runtime error: comparing uncomparable type []uint8"),
        _ => false,
    }
}

pub(crate) enum Part {
    Lit(&'static [u8]),
    Arg(u8),
}
pub(crate) fn format(parts: &[Part], args: &[Value]) -> Vec<u8> {
    use Value::*;
    let mut out = Vec::new();
    let mut args = args.iter();
    for part in parts {
        let verb = match part {
            Part::Lit(text) => {
                out.extend_from_slice(text);
                continue;
            }
            Part::Arg(v) => *v,
        };
        match (verb, args.next().expect("checked Go test packet")) {
            (b'v', Nil) => out.extend_from_slice(b"<nil>"),
            (b'v' | b'd', Number(_, n)) => write!(&mut out, "{}", n).unwrap(),
            (b'v', Bool(b)) => write!(&mut out, "{}", b).unwrap(),
            (b'v' | b's', Text(s)) => out.extend_from_slice(s.bytes()),
            (b'v', Error(e)) => out.extend_from_slice(e.text().bytes()),
            (b'q', Text(s)) => out.extend(go_quote(s)),
            (b'q', Bytes(s)) => out.extend(go_quote(&Str::new(&s.to_vec()))),
            (b'v', Bytes(s)) => {
                out.push(b'[');
                for (i, b) in s.to_vec().iter().enumerate() {
                    if i != 0 {
                        out.push(b' ');
                    }
                    write!(&mut out, "{}", b).unwrap();
                }
                out.push(b']');
            }
            _ => unreachable!("checked Go test packet format"),
        }
    }
    debug_assert!(args.next().is_none());
    out
}
