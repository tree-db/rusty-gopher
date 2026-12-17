use crate::go_string::Str;
use std::rc::Rc;

// Text errors keep allocation identity. A named int64 error keeps the
// original dynamic type and payload inline, with no heap allocation or
// evaluation of Error() during construction, copying, or comparison.
#[derive(Clone, Debug)]
pub enum Value {
    Text(Rc<Str>),
    Int { id: u32, value: i64 },
}
pub type GoError = Option<Value>;

impl Value {
    pub fn text(&self) -> Str {
        match self {
            Self::Text(s) => s.as_ref().clone(),
            Self::Int { id, value } => render(*id, *value),
        }
    }

    pub fn int_payload(&self) -> Option<(&'static str, i64)> {
        match self {
            Self::Int { id, value } => Some((type_tag(*id), *value)),
            Self::Text(_) => None,
        }
    }

    pub fn same(&self, other: &Self) -> bool {
        match (self, other) {
            (Self::Text(l), Self::Text(r)) => Rc::ptr_eq(l, r),
            (Self::Int { id: l, value: x }, Self::Int { id: r, value: y }) => l == r && x == y,
            _ => false,
        }
    }
}

pub fn new_text(value: Str) -> GoError {
    Some(Value::Text(Rc::new(value)))
}

pub(crate) fn new_int(id: u32, value: i64) -> GoError {
    Some(Value::Int { id, value })
}

pub fn error_text(err: &GoError) -> Str {
    match err {
        Some(v) => v.text(),
        None => Str::new(b"<nil>"),
    }
}

pub fn error_eq(left: &GoError, right: &GoError) -> bool {
    match (left, right) {
        (None, None) => true,
        (Some(l), Some(r)) => l.same(r),
        _ => false,
    }
}

pub(crate) fn as_int(err: &GoError, tag: u32) -> Option<i64> {
    match err {
        Some(Value::Int { id, value }) if *id == tag => Some(*value),
        _ => None,
    }
}
fn render(id: u32, value: i64) -> Str {
    match id {
        0 => crate::p_a62ec944aafc8c8e::_g_scalar_436f7272757074496e7075744572726f72_4572726f72(
            value,
        ),
        _ => unreachable!("unknown Go error tag"),
    }
}
fn type_tag(id: u32) -> &'static str {
    match id {
        0 => "example.org/ascii85-replay/encoding/ascii85.CorruptInputError",
        _ => unreachable!("unknown Go error tag"),
    }
}
