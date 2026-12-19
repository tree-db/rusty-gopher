use crate::go_string::Str;
use std::rc::Rc;

// Text errors keep allocation identity. A named int64 error keeps the
// original dynamic type and payload inline, with no heap allocation or
// evaluation of Error() during construction, copying, or comparison.
#[derive(Clone, Debug)]
pub enum Value {
    Text(Rc<Str>),
    Int { id: u32, value: i64 },
    RecordError_af33467272d980ef(crate::go_ptr::Ptr<crate::p_0b4fdd1a962ed812::g_issue>),
}
pub type GoError = Option<Value>;

impl Value {
    pub fn fmt_text(&self) -> Str { match self {
            Self::RecordError_af33467272d980ef(p) if p.is_nil() => Str::new(b"<nil>"),
            _ => self.text(),
        }
    }
    pub fn text(&self) -> Str {
        match self {
            Self::Text(s) => s.as_ref().clone(),
            Self::RecordError_af33467272d980ef(p) => crate::p_0b4fdd1a962ed812::g_issue::g_Error(p.clone()),
            Self::Int {id, value} => render(*id, *value),
        }
    }

    pub fn int_payload(&self) -> Option<(&'static str, i64)> {
        match self {
            Self::Int {id, value} => Some((type_tag(*id), *value)),
            Self::Text(_) | Self::RecordError_af33467272d980ef(_) => None,
        }
    }

    pub fn same(&self, other: &Self) -> bool {
        match (self, other) {
            (Self::Text(l), Self::Text(r)) => Rc::ptr_eq(l, r),
            (Self::RecordError_af33467272d980ef(l), Self::RecordError_af33467272d980ef(r)) => l.same_scalar_slot(r),
            (Self::Int {id:l, value:x}, Self::Int {id:r, value:y}) => l == r && x == y,
            _ => false,
        }
    }
}

pub fn new_text(value: Str) -> GoError {
    Some(Value::Text(Rc::new(value)))
}

pub(crate) fn new_int(id: u32, value: i64) -> GoError {
    Some(Value::Int {id, value})
}

pub fn error_text(err: &GoError) -> Str {
    match err {
        Some(v) => v.fmt_text(),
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
        Some(Value::Int {id, value}) if *id == tag => Some(*value),
        _ => None,
    }
}

pub(crate) fn as_RecordError_af33467272d980ef(mut err: &GoError) -> (crate::go_ptr::Ptr<crate::p_0b4fdd1a962ed812::g_issue>, bool) {
    while let Some(v) = err {
        match v {
            Value::RecordError_af33467272d980ef(p) => return (p.clone(), true),
            _ => break,
        }
    }
    (Default::default(), false)
}
fn render(id: u32, value: i64) -> Str {
match id {
_ => unreachable!("unknown Go error tag"),
}
}
fn type_tag(id: u32) -> &'static str {
match id {
_ => unreachable!("unknown Go error tag"),
}
}
