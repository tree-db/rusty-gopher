
#[cfg(not(all(target_os="linux",target_arch="x86_64")))]
compile_error!("closed native stock text/template requires Linux x86_64");
use std::io::{self, Write};

#[derive(Clone)]
pub(crate) enum Value {
    String(Vec<u8>),
    Int(i64),
    Bool(bool),
    List(Vec<Vec<u8>>),
    Fields(bool, Vec<(&'static [u8], Vec<u8>)>),
}
pub(crate) enum Op {
    Text(&'static [u8]),
    Dot,
    Field(&'static [u8]),
    If(&'static [Op], &'static [Op]),
    Range(&'static [Op], &'static [Op]),
}
pub(crate) fn concat(left: Value, right: Value) -> Value {
    let (Value::String(mut a), Value::String(b)) = (left, right) else {
        unreachable!("proved Go string concatenation");
    };
    a.extend_from_slice(&b);
    Value::String(a)
}
enum Context<'a> { Root(&'a Value), String(&'a [u8]) }
impl<'a> Context<'a> {
    fn truth(&self) -> bool {
        match self {
            Self::String(s) => !s.is_empty(),
            Self::Root(Value::String(s)) => !s.is_empty(),
            Self::Root(Value::Int(i)) => *i != 0,
            Self::Root(Value::Bool(b)) => *b,
            Self::Root(Value::List(v)) => !v.is_empty(),
            Self::Root(Value::Fields(record, fs)) => *record || !fs.is_empty(),
        }
    }
    fn dot(&self, out: &mut impl Write) -> io::Result<()> {
        match self {
            Self::String(s) => out.write_all(s),
            Self::Root(Value::String(s)) => out.write_all(s),
            Self::Root(Value::Int(i)) => write!(out,"{}",i),
            Self::Root(Value::Bool(b)) => write!(out,"{}",b),
            Self::Root(Value::List(items)) => {
                out.write_all(b"[")?;
                for (i, x) in items.iter().enumerate() {
                    if i != 0 { out.write_all(b" ")?; }
                    out.write_all(x)?;
                }
                out.write_all(b"]")
            }
            _ => unreachable!("proved dot format"),
        }
    }
}
fn render(ops: &[Op], value: &Context<'_>, out: &mut impl Write) -> io::Result<()> {
    for op in ops {
        match op {
            Op::Text(text) => out.write_all(text)?,
            Op::Dot => value.dot(out)?,
            Op::Field(name) => {
                let Context::Root(Value::Fields(_, entries)) = value else {
                    unreachable!("proved field lookup")
                };
                let bytes = entries.iter().find(|(k,_)| k==name).map(|(_,b)| b.as_slice()).unwrap_or(b"<no value>");
                out.write_all(bytes)?;
            }
            Op::If(yes, no) => render(if value.truth() { yes } else { no }, value, out)?,
            Op::Range(yes, no) => {
                let Context::Root(Value::List(items)) = value else {
                    unreachable!("proved string slice range")
                };
                if items.is_empty() {
                    render(no, value, out)?;
                } else {
                    for item in items {
                        render(yes, &Context::String(item.as_slice()), out)?;
                    }
                }
            }
        }
    }
    Ok(())
}
pub(crate) fn execute(ops: &[Op], data: &Value) {
    let mut out = io::stdout().lock();
    let _ = render(ops, &Context::Root(data), &mut out);
    let _ = out.flush();
}
