#[derive(Debug, Clone, Default)]
pub enum ScalarAny {
#[default]
Nil,
Bool(bool),
Str(crate::go_string::Str),
Int(i64),
Int8(i8),
Int16(i16),
Int32(i32),
Int64(i64),
Uint(u64),
Uint8(u8),
Uint16(u16),
Uint32(u32),
Uint64(u64),
Float64(f64),
}
impl ScalarAny { pub fn is_nil(&self) -> bool { matches!(self, Self::Nil) } }
