
// Inputs have been proved valid UTF-8. Default v2 does not request HTML or
// JavaScript escapes. Leave valid non-ASCII bytes untouched.
fn append_json_quoted(out: &mut Vec<u8>, text: &[u8]) {
    const HEX: &[u8; 16] = b"0123456789abcdef";
    out.push(b'"');
    for &ch in text {
        match ch {
            b'"' | b'\\' => { out.push(b'\\'); out.push(ch); }
            8 => out.extend_from_slice(b"\\b"),
            9 => out.extend_from_slice(b"\\t"),
            10 => out.extend_from_slice(b"\\n"),
            12 => out.extend_from_slice(b"\\f"),
            13 => out.extend_from_slice(b"\\r"),
            0..=31 => {
                out.extend_from_slice(b"\\u00");
                out.push(HEX[(ch >> 4) as usize]);
                out.push(HEX[(ch & 15) as usize]);
            }
            _ => out.push(ch),
        }
    }
    out.push(b'"');
}

pub(crate) fn marshal_record<T>(
    value: crate::go_ptr::Ptr<T>,
    encode: impl FnOnce(&mut RecordWriter, &T),
) -> crate::go_slice::Slice<u8> {
    if value.is_nil() {
        return crate::go_slice::Slice::literal(b"null".to_vec());
    }
    let mut out = RecordWriter { bytes: vec![b'{'], first: true, failed: false };
    value.with(|row| encode(&mut out, row));
    if !out.failed { out.bytes.push(b'}'); }
    crate::go_slice::Slice::literal(out.bytes)
}

pub(crate) struct RecordWriter {
    bytes: Vec<u8>,
    first: bool,
    failed: bool,
}

impl RecordWriter {
    fn member(&mut self, key: &[u8]) -> bool {
        if self.failed { return false; }
        if !self.first { self.bytes.push(b','); }
        self.first = false;
        append_json_quoted(&mut self.bytes, key);
        true
    }

    pub(crate) fn add_int(&mut self, key: &[u8], value: &i64) {
        if !self.member(key) { return; }
        self.bytes.push(b':');
        self.bytes.extend_from_slice(value.to_string().as_bytes());
    }

    pub(crate) fn add_bool(&mut self, key: &[u8], value: &bool) {
        if !self.member(key) { return; }
        self.bytes.extend_from_slice(if *value { b":true" } else { b":false" });
    }

    pub(crate) fn add_string(&mut self, key: &[u8], value: &crate::go_string::Str) {
        if !self.member(key) { return; }
        if std::str::from_utf8(value.bytes()).is_err() {
            self.failed = true;
            return;
        }
        self.bytes.push(b':');
        append_json_quoted(&mut self.bytes, value.bytes());
    }

    pub(crate) fn add_strings(&mut self, key: &[u8], value: &crate::go_slice::Slice<crate::go_string::Str>) {
        if !self.member(key) { return; }
        // Default v2 encodes nil and empty []string identically.
        self.bytes.extend_from_slice(b":[");
        value.with_values(|values| {
            for (i, value) in values.iter().enumerate() {
                // An invalid string aborts without committing the delimiter.
                // Marshal still returns the prefix it has finished so far.
                if std::str::from_utf8(value.bytes()).is_err() {
                    self.failed = true;
                    return;
                }
                if i != 0 { self.bytes.push(b','); }
                append_json_quoted(&mut self.bytes, value.bytes());
            }
            self.bytes.push(b']');
        });
    }
}
