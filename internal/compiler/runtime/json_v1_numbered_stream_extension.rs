
// Typed optional v1 UseNumber leaf; appended only under its own
// certified source and runtime ABI gate.
mod numbered {
// Sibling of the scoped JSON v1 grammar. It is linked only by a typed,
// certified Decoder.UseNumber -> Decode(&any) lowering; do not add it
// unconditionally to the record-Example crate or to the default JSON path.
// A frame is one actual live Reader value, never a pre-decoded output.
use super::{json_value_end, space, text, ws};
use crate::go_closed_any::{JsonNumber, ScalarAny};
use crate::go_map::Map;
use crate::go_slice::Slice;
use crate::go_string::Str;

enum Parent {
    Array(Slice<ScalarAny>),
    Object {
        map: Map<Str, ScalarAny>,
        key: Option<Str>,
    },
}

// The initial closed source gate admits only ordinary finite JSON frames
// with bounded depth. The existing scanner validates the whole frame
// before this pass. This construction has no Rust recursive parse stack.
fn finish(stack: &mut [Parent], root: &mut Option<ScalarAny>, value: ScalarAny) -> Option<()> {
    match stack.last_mut() {
        Some(Parent::Array(items)) => {
            // encoding/json's []any starts non-nil and appends one value at
            // a time. Keep the observable Go capacity/backing semantics by
            // using the one established heap-profile append adapter.
            *items = std::mem::take(items).append_values(vec![value], 16, true);
        }
        Some(Parent::Object { map, key }) => {
            // The complete validation pass proved a key precedes every
            // value. Overwriting duplicate keys happens in Go source order.
            map.put(key.take()?, value);
        }
        None => {
            if root.is_some() {
                return None;
            }
            *root = Some(value);
        }
    }
    Some(())
}

pub(super) fn box_frame(frame: &[u8]) -> Option<ScalarAny> {
    let end = json_value_end(frame)?;
    if !frame[end..].iter().copied().all(space) {
        return None;
    }
    let data = &frame[..end];
    let mut stack = Vec::new();
    let mut root = None;
    let mut i = 0;
    while i < data.len() {
        let c = data[i];
        let value = match c {
            c if space(c) || c == b',' || c == b':' => { i += 1; continue; }
            b'[' => {
                stack.push(Parent::Array(Slice::make(0, None)));
                i += 1;
                continue;
            }
            b'{' => {
                stack.push(Parent::Object { map: Map::literal(Vec::new()), key: None });
                i += 1;
                continue;
            }
            b']' => {
                i += 1;
                let Parent::Array(items) = stack.pop()? else { return None };
                ScalarAny::Array(items)
            }
            b'}' => {
                i += 1;
                let Parent::Object { map, key: None } = stack.pop()? else { return None };
                ScalarAny::Object(map)
            }
            b'n' => { i += 4; ScalarAny::Nil }
            b't' => { i += 4; ScalarAny::Bool(true) }
            b'f' => { i += 5; ScalarAny::Bool(false) }
            b'"' => {
                let decoded = go_json_utf8(text(data, &mut i)?);
                let str = Str::new(&decoded);
                let mut look = i;
                ws(data, &mut look);
                if data.get(look) == Some(&b':') {
                    let Some(Parent::Object { key, .. }) = stack.last_mut() else { return None };
                    if key.replace(str).is_some() {
                        return None;
                    }
                    continue;
                }
                ScalarAny::Str(str)
            }
            b'-' | b'0'..=b'9' => {
                let start = i;
                i += 1;
                while data.get(i).is_some_and(|b| {
                    matches!(*b, b'0'..=b'9' | b'-' | b'+' | b'.' | b'e' | b'E')
                }) {
                    i += 1;
                }
                // No float cast, integer parse, exponent normalization, or
                // string tag. This is E's nominal encoding/json.Number.
                ScalarAny::JsonNumber(JsonNumber(Str::new(&data[start..i])))
            }
            _ => return None,
        };
        finish(&mut stack, &mut root, value)?;
    }
    if stack.is_empty() { root } else { None }
}

fn go_json_utf8(bytes: Vec<u8>) -> Vec<u8> {
    if std::str::from_utf8(&bytes).is_ok() {
        return bytes;
    }
    // Go unquote advances by one byte on an invalid raw rune, unlike
    // from_utf8_lossy on a partially valid multibyte sequence.
    let mut remaining = bytes.as_slice();
    let mut clean = Vec::with_capacity(remaining.len());
    while !remaining.is_empty() {
        match std::str::from_utf8(remaining) {
            Ok(_) => {
                clean.extend_from_slice(remaining);
                break;
            }
            Err(e) => {
                let at = e.valid_up_to();
                clean.extend_from_slice(&remaining[..at]);
                clean.extend_from_slice(b"\xEF\xBF\xBD");
                remaining = &remaining[at + 1..];
            }
        }
    }
    clean
}
}

impl RecordDecoder {
    pub(crate) fn next_numbered(&mut self) -> Result<Option<crate::go_closed_any::ScalarAny>, GError> {
        let Some(frame) = self.next_frame()? else { return Ok(None) };
        numbered::box_frame(frame).map(Some).ok_or_else(unexpected_eof)
    }
}

// Only emitted after verified pointer/Reader and UseNumber lifetime plan.
// The private destination address is unaliased; &mut changes the original
// Go slot without broadening the compiler's general *any pointer support.
#[derive(Clone)]
pub(crate) struct NumberedDecoder(crate::go_ptr::Ptr<NumberedState>);

struct NumberedState {
    window: RecordDecoder,
    use_number: bool,
}

impl NumberedDecoder {
    pub(crate) fn new_numbered(input: Reader) -> Self {
        Self(crate::go_ptr::Ptr::new(NumberedState {
            window: RecordDecoder::new(input),
            use_number: false,
        }))
    }

    pub(crate) fn set_use_number(&self) {
        self.0.with_mut(|s| s.use_number = true);
    }

    pub(crate) fn decode_into(&self, slot: &mut crate::go_closed_any::ScalarAny) -> GError {
        let next = self.0.with_mut(|s| {
            assert!(s.use_number, "typed v1 decoder mode missing");
            s.window.next_numbered()
        });
        match next {
            Ok(Some(value)) => {
                *slot = value;
                None
            }
            Ok(None) => crate::go_io::eof(),
            Err(err) => err,
        }
    }
}
