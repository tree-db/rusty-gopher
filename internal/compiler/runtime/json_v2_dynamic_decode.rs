
// The closed dynamic view is deliberately attached to certified JSON-v2
// locals. It is not the representation of ordinary Go any.
pub(crate) type DynamicObject = crate::go_map::Map<Str, DynamicValue>;

#[derive(Clone, Debug, Default)]
pub(crate) enum DynamicValue {
    #[default]
    Nil,
    Bool(bool),
    Number(f64),
    Text(Str),
    List(Slice<DynamicValue>),
}

impl DynamicValue {
    pub(crate) fn into_bool(self) -> bool {
        match self {
            Self::Bool(value) => value,
            _ => unreachable!("certified JSON v2 bool assertion"),
        }
    }

    pub(crate) fn into_f64(self) -> f64 {
        match self {
            Self::Number(value) => value,
            _ => unreachable!("certified JSON v2 binary64 assertion"),
        }
    }

    pub(crate) fn into_text(self) -> Str {
        match self {
            Self::Text(value) => value,
            _ => unreachable!("certified JSON v2 string assertion"),
        }
    }

    pub(crate) fn into_array(self) -> Slice<DynamicValue> {
        match self {
            Self::List(value) => value,
            _ => unreachable!("certified JSON v2 list assertion"),
        }
    }

    fn append_display(&self, out: &mut Vec<u8>) {
        match self {
            Self::Nil => out.extend_from_slice(b"<nil>"),
            Self::Bool(value) => {
                out.extend_from_slice(if *value { b"true" } else { b"false" });
            }
            Self::Number(value) => crate::go_string::append_go_shortest_f64(out, *value),
            Self::Text(value) => out.extend_from_slice(value.bytes()),
            Self::List(value) => {
                out.push(b'[');
                value.with_values(|items| {
                    for (i, item) in items.iter().enumerate() {
                        if i != 0 { out.push(b' '); }
                        item.append_display(out);
                    }
                });
                out.push(b']');
            }
        }
    }
}

fn dynamic_number(parser: &mut RecordReader<'_>) -> DecodeResult<f64> {
    parser.ws();
    let mut n = if parser.rest.first() == Some(&b'-') { 1 } else { 0 };
    let start = n;
    while parser.rest.get(n).is_some_and(u8::is_ascii_digit) {
        n += 1;
    }
    if n == start || (n - start > 1 && parser.rest[start] == b'0') {
        return Err(DecodeError);
    }
    if parser.rest.get(n) == Some(&b'.') {
        n += 1;
        let fraction = n;
        while parser.rest.get(n).is_some_and(u8::is_ascii_digit) {
            n += 1;
        }
        if n == fraction {
            return Err(DecodeError);
        }
    }
    if n > 20 {
        return Err(DecodeError);
    }
    let (digits, rest) = parser.rest.split_at(n);
    let number = std::str::from_utf8(digits).map_err(|_| DecodeError)?
        .parse::<f64>().map_err(|_| DecodeError)?;
    if !number.is_finite() {
        return Err(DecodeError);
    }
    parser.rest = rest;
    Ok(number)
}

fn dynamic_atom(parser: &mut RecordReader<'_>) -> DecodeResult<DynamicValue> {
    parser.ws();
    match parser.rest.first().copied() {
        Some(b'n') if parser.keyword(b"null") => Ok(DynamicValue::Nil),
        Some(b't') if parser.keyword(b"true") => Ok(DynamicValue::Bool(true)),
        Some(b'f') if parser.keyword(b"false") => Ok(DynamicValue::Bool(false)),
        Some(b'"') => Ok(DynamicValue::Text(Str::new(&parser.text()?))),
        Some(b'-' | b'0'..=b'9') => Ok(DynamicValue::Number(dynamic_number(parser)?)),
        _ => Err(DecodeError),
    }
}

fn dynamic_member(parser: &mut RecordReader<'_>) -> DecodeResult<DynamicValue> {
    if !parser.take(b'[') {
        return dynamic_atom(parser);
    }
    let mut items = Vec::new();
    if !parser.take(b']') {
        loop {
            if items.len() == 32 {
                return Err(DecodeError);
            }
            items.push(dynamic_atom(parser)?);
            if parser.take(b']') {
                break;
            }
            parser.expect(b',')?;
        }
    }
    // The typed consumer proof hides spare capacity and prevents a
    // dynamic header escape; [] itself remains nonnil.
    Ok(DynamicValue::List(Slice::literal(items)))
}

pub(crate) fn decode_dynamic_object(input: &[u8]) -> DecodeResult<DynamicObject> {
    if input.len() > 4096 {
        return Err(DecodeError);
    }
    let mut parser = RecordReader { rest: input };
    if parser.keyword(b"null") {
        parser.finish()?;
        return Ok(DynamicObject::default());
    }
    parser.expect(b'{')?;
    let mut members = Vec::new();
    let mut seen = std::collections::BTreeSet::new();
    if !parser.take(b'}') {
        loop {
            let name = parser.text()?;
            if seen.len() == 16 || !seen.insert(name.clone()) {
                return Err(DecodeError);
            }
            parser.expect(b':')?;
            let value = dynamic_member(&mut parser)?;
            members.push((Str::new(&name), value));
            if parser.take(b'}') {
                break;
            }
            parser.expect(b',')?;
        }
    }
    parser.finish()?;
    Ok(DynamicObject::literal(members))
}

pub(crate) fn print_dynamic_object(value: &DynamicObject) {
    use std::io::Write as _;
    let mut out = b"map[".to_vec();
    let mut keys = value.keys_at_range_start();
    keys.sort_by(|a, b| a.bytes().cmp(b.bytes()));
    for (i, key) in keys.iter().enumerate() {
        if i != 0 { out.push(b' '); }
        out.extend_from_slice(key.bytes());
        out.push(b':');
        value.get(key).append_display(&mut out);
    }
    out.extend_from_slice(b"]\n");
    let _ = std::io::stdout().lock().write_all(&out);
}

pub(crate) fn print_dynamic_f64(value: f64) {
    use std::io::Write as _;
    let mut out = Vec::new();
    crate::go_string::append_go_shortest_f64(&mut out, value);
    out.push(b'\n');
    let _ = std::io::stdout().lock().write_all(&out);
}
