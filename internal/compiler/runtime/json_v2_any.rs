
// Native Go-v2 dynamic value workspace. Store children by index to avoid
// recursive Drop or formatting stacks at the pinned JSON depth limit.
use std::collections::BTreeMap;
use std::rc::Rc;

enum AnyNode {
    Nil,
    Bool(bool),
    Float(f64),
    Text(Str),
    List(Vec<usize>),
    Map(BTreeMap<Vec<u8>, usize>),
}
struct AnyArena(Vec<AnyNode>);
impl AnyArena {
    fn push(&mut self, n: AnyNode) -> usize {
        let i = self.0.len();
        self.0.push(n);
        i
    }
}

#[derive(Clone)]
pub(crate) struct AnyValue {
    arena: Rc<AnyArena>,
    at: usize,
}

impl AnyValue {
    fn child(&self, at: usize) -> Self {
        Self { arena: self.arena.clone(), at }
    }

    pub(crate) fn map_index(&self, key: Str) -> Self {
        if let AnyNode::Map(m) = &self.arena.0[self.at] {
            return self.child(m.get(key.bytes()).copied().unwrap_or(0));
        }
        self.child(0)
    }

    pub(crate) fn want_list(self) -> Self {
        if !matches!(&self.arena.0[self.at], AnyNode::List(_)) {
            terminal_json_panic(&self.assertion_error("[]interface {}"));
        }
        self
    }

    pub(crate) fn index(&self, idx: i64) -> Self {
        if let AnyNode::List(nodes) = &self.arena.0[self.at] {
            if let Some(&v) = usize::try_from(idx).ok().and_then(|i| nodes.get(i)) { return self.child(v); }
            terminal_json_index_panic(idx, nodes.len());
        }
        unreachable!("only a previously checked JSON list reaches this operation")
    }

    pub(crate) fn want_float(self) -> f64 {
        if let AnyNode::Float(f) = self.arena.0[self.at] { return f; }
        terminal_json_panic(&self.assertion_error("float64"))
    }

    pub(crate) fn want_string(self) -> Str {
        if let AnyNode::Text(s) = &self.arena.0[self.at] { return s.clone(); }
        terminal_json_panic(&self.assertion_error("string"))
    }

    fn assertion_error(&self, want: &str) -> Vec<u8> {
        let shape = match &self.arena.0[self.at] {
            AnyNode::Nil => "nil",
            AnyNode::Bool(_) => "bool",
            AnyNode::Float(_) => "float64",
            AnyNode::Text(_) => "string",
            AnyNode::List(_) => "[]interface {}",
            AnyNode::Map(_) => "map[string]interface {}",
        };
        format!("interface conversion: interface {{}} is {shape}, not {want}").into_bytes()
    }

    fn append_display(&self, out: &mut Vec<u8>) {
        enum Item<'a> { Value(usize), Key(&'a [u8]), Byte(u8) }
        let mut todo = vec![Item::Value(self.at)];
        while let Some(x) = todo.pop() {
            match x {
                Item::Key(k) => { out.extend_from_slice(k); out.push(b':'); },
                Item::Byte(b) => out.push(b),
                Item::Value(v) => match &self.arena.0[v] {
                    AnyNode::Nil => out.extend_from_slice(b"<nil>"),
                    AnyNode::Bool(b) => out.extend_from_slice(if *b { b"true" } else { b"false" }),
                    AnyNode::Float(f) => crate::go_string::append_go_shortest_f64(out, *f),
                    AnyNode::Text(s) => out.extend_from_slice(s.bytes()),
                    AnyNode::List(children) => {
                        out.push(b'[');
                        todo.push(Item::Byte(b']'));
                        for (i, &child) in children.iter().enumerate().rev() {
                            todo.push(Item::Value(child));
                            if i != 0 { todo.push(Item::Byte(b' ')); }
                        }
                    },
                    AnyNode::Map(children) => {
                        out.extend_from_slice(b"map[");
                        todo.push(Item::Byte(b']'));
                        for (i, (k,&child)) in children.iter().enumerate().rev() {
                            todo.push(Item::Value(child));
                            todo.push(Item::Key(k));
                            if i != 0 { todo.push(Item::Byte(b' ')); }
                        }
                    },
                },
            }
        }
    }
    pub(crate) fn print_map(&self) {
        // A typed nil Go map prints map[], unlike an interface holding nil.
        let mut out = Vec::new();
        if self.at == 0 { out.extend_from_slice(b"map[]"); } else { self.append_display(&mut out); }
        print_json_line(out);
    }
}

pub(crate) fn print_float(f: f64) {
    let mut out = Vec::new();
    crate::go_string::append_go_shortest_f64(&mut out, f);
    print_json_line(out);
}

fn print_json_line(mut out: Vec<u8>) {
    use std::io::Write as _;
    out.push(b'\n');
    let _ = std::io::stdout().lock().write_all(&out);
}


type AnyResult<T> = Result<T, Vec<u8>>;

impl<'a> Reader<'a> {
    // Go's token lookahead consumes a separator and JSON whitespace before
    // deciding whether a comma was needed. Either closing kind suppresses
    // that comma; still report the original colon and container pointer.
    fn colon_before_close(&self) -> bool {
        if self.input.get(self.i) != Some(&b':') { return false; }
        matches!(self.input[self.i+1..].iter().copied()
            .find(|c| !matches!(c, b' ' | b'\r' | b'\n' | b'\t')),
            Some(b'}' | b']'))
    }

    fn syntax(&self, msg: &str, pointer: &[u8], offset: usize) -> Vec<u8> {
        let mut out = format!("jsontext: {msg}").into_bytes();
        if !pointer.is_empty() {
            out.extend_from_slice(b" within ");
            out.extend(crate::go_string::go_quote(&Str::new(&truncate_pointer(pointer))));
        }
        if offset > 0 { out.extend(format!(" after offset {offset}").into_bytes()); }
        out
    }

    fn bad(&self, what: &str, pointer: &[u8], offset: usize) -> Vec<u8> {
        let Some(&byte) = self.input.get(offset) else { return self.syntax("unexpected EOF", pointer, offset); };
        let quoted = match byte {
            b'\'' => "'\\''".to_owned(),
            b'\\' => "'\\\\'".to_owned(),
            b'\n' => "'\\n'".to_owned(),
            b'\r' => "'\\r'".to_owned(),
            b'\t' => "'\\t'".to_owned(),
            b'\x07' => "'\\a'".to_owned(),
            b'\x08' => "'\\b'".to_owned(),
            b'\x0b' => "'\\v'".to_owned(),
            b'\x0c' => "'\\f'".to_owned(),
            0..=31 | 127 => format!("'\\x{byte:02x}'"),
            0x20..=0x7e => format!("'{}'", byte as char),
            _ => {
                let rest = &self.input[offset..];
                let rune = (1..=4).filter_map(|n|std::str::from_utf8(rest.get(..n)?).ok()?.chars().next()).next();
                if let Some(r) = rune {
                    let mut buf=[0;4];
                    let q=crate::go_string::go_quote(&Str::new(r.encode_utf8(&mut buf).as_bytes()));
                    format!("'{}'", String::from_utf8_lossy(&q[1..q.len()-1]))
                } else { format!("'\\x{byte:02x}'") }
            },
        };
        self.syntax(&format!("invalid character {quoted} {what}"), pointer, offset)
    }

    fn strict_literal(&mut self, token: &[u8], ptr: &[u8]) -> AnyResult<()> {
        self.space();
        for &b in token {
            if self.input.get(self.i) != Some(&b) {
                let word = std::str::from_utf8(token).expect("ASCII literal");
                return Err(self.bad(&format!("in literal {word} (expecting '{}')", b as char), ptr, self.i));
            }
            self.i += 1;
        }
        Ok(())
    }

    fn text_diagnostic(&mut self, ptr: &[u8]) -> AnyResult<Vec<u8>> {
        // Fast success path uses the same strict typed JSON reader. Revisit
        // malformed string tokens to recover the exact wire byte offset.
        self.space();
        let start = self.i;
        if let Ok(s) = self.text() { return Ok(s); }
        self.i = start + 1;
        while let Some(&b) = self.input.get(self.i) {
            match b {
                b'\\' => {
                    let at = self.i;
                    match self.input.get(at + 1) {
                        Some(b'"'| b'\\' | b'/' | b'b' | b'f' | b'n' | b'r' | b't') => self.i += 2,
                        Some(b'u') => {
                            self.i += 2;
                            let available = &self.input[self.i..self.input.len().min(self.i+4)];
                            if available.len() < 4 && available.iter().all(u8::is_ascii_hexdigit) {
                                return Err(self.syntax("unexpected EOF", ptr, at));
                            }
                            if let Ok(cp) = self.hex4() {
                                if !(0xd800..=0xdfff).contains(&cp) { continue; }
                                if self.input[self.i..].starts_with(b"\\u") {
                                    self.i += 2;
                                    if let Ok(tail) = self.hex4() {
                                        if (0xd800..=0xdbff).contains(&cp) && (0xdc00..=0xdfff).contains(&tail) { continue; }
                                    }
                                }
                                let following=&self.input[at+6..];
                                if following.is_empty() || following==b"\\" ||
                                    following.starts_with(b"\\u") && following.len()<6 && following[2..].iter().all(u8::is_ascii_hexdigit) {
                                    return Err(self.syntax("unexpected EOF", ptr, at));
                                }
                                return Err(self.escape_error(ptr, at, 12));
                            }
                            return Err(self.escape_error(ptr, at, 6));
                        },
                        Some(_) => {
                            return Err(self.escape_error(ptr, at, 2));
                        },
                        None => return Err(self.syntax("unexpected EOF", ptr, at)),
                    }
                },
                0..=31 => return Err(self.bad("in string (expecting non-control character)", ptr, self.i)),
                b'"' => break,
                32..=127 => self.i += 1,
                _ => {
                    let input = &self.input[self.i..];
                    if let Some(len) = (2..=4).find(|&n| input.get(..n).and_then(|q|std::str::from_utf8(q).ok()).is_some()) { self.i += len; }
                    else {
                        let incomplete=std::str::from_utf8(input).err().is_some_and(|e|e.valid_up_to()==0 && e.error_len().is_none());
                        return Err(self.syntax(if incomplete { "unexpected EOF" } else { "invalid UTF-8" }, ptr, self.i));
                    }
                },
            }
        }
        Err(self.syntax("unexpected EOF", ptr, self.i))
    }

    fn escape_error(&self, ptr: &[u8], at: usize, width: usize) -> Vec<u8> {
        let bytes=&self.input[at..self.input.len().min(at+width)];
        let escaped = match std::str::from_utf8(bytes) {
            // jsonwire rejects raw backticks, RuneError, whitespace, and
            // non-printable runes. U+0020 is the only Go-printable whitespace.
            Ok(s) if s.chars().all(|c| c != ' ' && c != '\u{fffd}' && c != '`'
                && crate::go_string::is_go_print(c as u32)) => format!("`{s}`"),
            _ => String::from_utf8(crate::go_string::go_quote(&Str::new(bytes))).expect("quoted Go text is valid"),
        };
        let label=if bytes.len()>6 {"surrogate pair"} else {"escape sequence"};
        self.syntax(&format!("invalid {label} {escaped} in string"), ptr, at)
    }

    fn number_diagnostic(&mut self, ptr: &[u8]) -> AnyResult<&'a [u8]> {
        let start = self.i;
        match self.number() {
            Ok(token) => Ok(token),
            Err(()) if self.i == self.input.len() => Err(self.syntax("unexpected EOF", ptr, start)),
            Err(()) => Err(self.bad("in number (expecting digit)", ptr, self.i)),
        }
    }

    fn strict_name(
        &mut self, ptr: &[u8], names: &BTreeMap<Vec<u8>,usize>, read_value: bool,
    ) -> AnyResult<Vec<u8>> {
        self.space();
        let Some(b) = self.peek() else { return Err(self.syntax("unexpected EOF", ptr, self.i)); };
        if b != b'"' {
            let start = self.i;
            match b {
                b'n' => self.strict_literal(b"null", ptr)?,
                b't' => self.strict_literal(b"true", ptr)?,
                b'f' => self.strict_literal(b"false", ptr)?,
                b'-' | b'0'..=b'9' => { self.number_diagnostic(ptr)?; },
                b'[' | b'{' if read_value => self.validate_compound_name(ptr, !names.is_empty())?,
                b'[' | b'{' => {},
                _ => return Err(self.bad("at start of value", ptr, self.i)),
            }
            return Err(self.syntax("object member name must be a string", ptr, start));
        }
        self.unique_quoted_name(ptr, |key| names.contains_key(key))
    }

    fn unique_quoted_name(
        &mut self, ptr: &[u8], contains: impl FnOnce(&[u8]) -> bool,
    ) -> AnyResult<Vec<u8>> {
        let key = self.text_diagnostic(ptr)?;
        if contains(&key) {
            let mut err=self.syntax("duplicate object member name", &[], 0);
            err.push(b' ');
            err.extend(crate::go_string::go_quote(&Str::new(&key)));
            if !ptr.is_empty() {
                err.extend_from_slice(b" within ");
                err.extend(crate::go_string::go_quote(&Str::new(&truncate_pointer(ptr))));
            }
            return Err(err);
        }
        Ok(key)
    }

    // The typed map key uses Go jsontext.ReadValue, so an illegal compound
    // key's syntax is checked before its kind is rejected. Dynamic nested
    // objects use ReadToken instead and reject the opening delimiter. This
    // validator never constructs a value or converts numbers to floats.
    fn validate_compound_name(&mut self, ptr: &[u8], outer_has_members: bool) -> AnyResult<()> {
        use std::collections::BTreeSet;
        enum Frame {
            Array { path_len: usize, index: usize },
            Object { path_len: usize, names: BTreeSet<Vec<u8>> },
        }

        let mut path = ptr.to_vec();
        let mut stack = Vec::new();
        'value: loop {
            match self.peek() {
                Some(b'[' | b'{') => {
                    // The surrounding typed map itself occupies one frame.
                    if stack.len() + 1 >= 10000 {
                        return Err(self.syntax("exceeded max depth", &path, self.i));
                    }
                    let kind = self.input[self.i];
                    self.i += 1;
                    let path_len = path.len();
                    if kind == b'[' {
                        if !self.eat(b']') {
                            if self.peek().is_none() { return Err(self.bad("at start of value", &path, self.i)); }
                            stack.push(Frame::Array { path_len, index: 0 });
                            push_pointer_token(&mut path, b"0");
                            continue 'value;
                        }
                    } else if !self.eat(b'}') {
                        let mut names = BTreeSet::new();
                        self.compound_member(&mut path, &mut names)?;
                        stack.push(Frame::Object { path_len, names });
                        continue 'value;
                    }
                }
                Some(b'n') => self.strict_literal(b"null", &path)?,
                Some(b't') => self.strict_literal(b"true", &path)?,
                Some(b'f') => self.strict_literal(b"false", &path)?,
                Some(b'"') => { self.text_diagnostic(&path)?; },
                Some(b'-' | b'0'..=b'9') => { self.number_diagnostic(&path)?; },
                // The streaming decoder still sees the outer object.
                Some(b']') if outer_has_members => {
                    let parent = path.rsplitn(2, |&c| c == b'/').nth(1).unwrap_or(&[]);
                    return Err(self.bad("after object value (expecting ',' or '}')", parent, self.i));
                }
                _ => return Err(self.bad("at start of value", &path, self.i)),
            }
            while let Some(frame) = stack.pop() {
                match frame {
                    Frame::Array { path_len, index } => {
                        path.truncate(path_len);
                        if self.eat(b']') { continue; }
                        if !self.eat(b',') {
                            return Err(self.bad("after array element (expecting ',' or ']')", &path, self.i));
                        }
                        if self.peek().is_none() { return Err(self.bad("at start of value", &path, self.i)); }
                        let index = index + 1;
                        push_pointer_token(&mut path, index.to_string().as_bytes());
                        stack.push(Frame::Array { path_len, index });
                    }
                    Frame::Object { path_len, mut names } => {
                        path.truncate(path_len);
                        if self.eat(b'}') { continue; }
                        if !self.eat(b',') {
                            return Err(self.bad("after object value (expecting ',' or '}')", &path, self.i));
                        }
                        self.compound_member(&mut path, &mut names)?;
                        stack.push(Frame::Object { path_len, names });
                    }
                }
                continue 'value;
            }
            return Ok(());
        }
    }

    fn compound_member(
        &mut self, path: &mut Vec<u8>, names: &mut std::collections::BTreeSet<Vec<u8>>,
    ) -> AnyResult<()> {
        if self.peek() != Some(b'"') {
            return Err(self.bad("at start of string (expecting '\"')", path, self.i));
        }
        let key = self.unique_quoted_name(path, |key| names.contains(key))?;
        push_pointer_token(path, &key);
        names.insert(key);
        if !self.eat(b':') {
            return Err(self.bad("after object name (expecting ':')", path, self.i));
        }
        Ok(())
    }
}

fn truncate_pointer(path:&[u8]) -> Vec<u8> {
    if path.len() <= 100 { return path.to_vec(); }
    let mut lo=path[..50].iter().rposition(|&b|b==b'/').filter(|&i|i>0).unwrap_or(50);
    let mut hi=path.len()-50;
    if let Some(i)=path[hi..].iter().position(|&b|b==b'/') { hi+=i+1; }
    while lo>0 && path[lo]&0xc0==0x80 { lo-=1; }
    while hi<path.len() && path[hi]&0xc0==0x80 { hi+=1; }
    let gap=&path[lo..hi];
    let count=gap.iter().filter(|&&c|c==b'/').count();
    let mut dots=match count {0=>"…",1=>"…/…",_=>"…/…/…"};
    if count>0 && gap.first()==Some(&b'/') { dots=dots.trim_start_matches('…'); }
    if count>0 && gap.last()==Some(&b'/') { dots=dots.trim_end_matches('…'); }
    [&path[..lo],dots.as_bytes(),&path[hi..]].concat()
}

fn push_pointer_token(path: &mut Vec<u8>, key: &[u8]) {
    path.push(b'/');
    for &b in key {
        match b {
            b'/' => path.extend_from_slice(b"~1"),
            b'~' => path.extend_from_slice(b"~0"),
            _ => path.push(b),
        }
    }
}

fn incompatible_root(kind: &str, offset: usize) -> Vec<u8> {
    let mut err = format!("json: cannot unmarshal JSON {kind} into Go map[string]interface {{}}").into_bytes();
    if offset != 0 {
        err.extend_from_slice(format!(" after offset {offset}").as_bytes());
    }
    err
}

// Go 1.26.3's binary64 fast-path decision (internal/strconv/atofeisel.go),
// using its existing pinned table. An uncertain product, subnormal result,
// or overflow falls back rather than inventing an approximate answer.
fn go_json_eisel64(mantissa: u64, exp10: i64) -> Option<f64> {
    let ((power_hi, power_lo), exp2) = crate::go_string::go_json_decimal_power(exp10)?;
    let shift = mantissa.leading_zeros();
    let m = mantissa << shift;
    let full = u128::from(m) * u128::from(power_hi);
    let mut hi = (full >> 64) as u64;
    let mut lo = full as u64;

    if hi & 0x1ff == 0x1ff && lo.wrapping_add(m) < m {
        let low_product = u128::from(m) * u128::from(power_lo);
        let (merged_lo, carry) = lo.overflowing_add((low_product >> 64) as u64);
        hi = hi.wrapping_add(u64::from(carry));
        lo = merged_lo;
        if hi & 0x1ff == 0x1ff && lo == u64::MAX && (low_product as u64).wrapping_add(m) < m {
            return None;
        }
    }

    let msb = hi >> 63;
    let mut exp = exp2 + 63 + 1023 - shift as i32 - (1 ^ msb) as i32;
    let proof = hi >> (msb + 9);
    if lo == 0 && hi & 0x1ff == 0 && proof & 3 == 1 {
        return None;
    }
    let mut rounded = (proof + (proof & 1)) >> 1;
    if rounded >> 53 != 0 {
        rounded >>= 1;
        exp += 1;
    }
    if !(1..0x7ff).contains(&exp) {
        return None;
    }
    Some(f64::from_bits((exp as u64) << 52 | rounded & ((1 << 52) - 1)))
}

// Parse only a lexically checked JSON number. For an ordinary token the
// native parser already does binary64 nearest-even. On longer inputs,
// preserve Go's exponent parser and its two different decimal positions:
// readFloat counts all significant digits; the fallback decimal.set stores
// at most 800, and records the point using only the digits it kept.
fn go_json_f64(buf: &[u8]) -> f64 {
    const KEEP: usize = 800;
    if buf.len() <= KEEP {
        return std::str::from_utf8(buf).expect("ASCII numeric token")
            .parse().expect("lexically valid JSON number");
    }

    let neg = buf[0] == b'-';
    let mut end = usize::from(neg);
    let mut digits = [0; KEEP];
    let (mut total, mut full_point, mut kept_point) = (0i64, 0i64, 0i64);
    let (mut short, mut dot, mut sticky, mut short_sticky) = (0u64, false, false, false);
    while let Some(&b) = buf.get(end) {
        end += 1;
        match b {
            b'.' => {
                dot = true;
                full_point = total;
                kept_point = total.min(KEEP as i64);
            }
            b'0' if total == 0 => {
                full_point -= 1;
                kept_point -= 1;
            }
            b'0'..=b'9' => {
                if total < 19 {
                    short = short * 10 + u64::from(b - b'0');
                } else {
                    short_sticky |= b != b'0';
                }
                if total < KEEP as i64 {
                    digits[total as usize] = b;
                } else {
                    sticky |= b != b'0';
                }
                total += 1;
            }
            b'e' | b'E' => {
                end -= 1;
                break;
            }
            _ => unreachable!("only lexically validated JSON reaches float conversion"),
        }
    }
    if total == 0 {
        return if neg { -0.0 } else { 0.0 };
    }
    if !dot {
        full_point = total;
        kept_point = total.min(KEEP as i64);
    }

    let mut exponent = 0i64;
    if let Some(raw) = buf.get(end + 1..) {
        let prefix = raw.first().copied();
        let digits = if matches!(prefix, Some(b'+' | b'-')) { &raw[1..] } else { raw };
        for &b in digits {
            // Go keeps the first value reaching at least 10000, and ignores
            // remaining exponent digits. This differs from clamping to 10000.
            if exponent >= 10000 { break; }
            exponent = 10 * exponent + i64::from(b - b'0');
        }
        if prefix == Some(b'-') { exponent = -exponent; }
    }

    if full_point != kept_point {
        // There are over 800 significant integer digits here, hence 19
        // short digits and a mantissa above 2^52 (no Go exact-arithmetic path).
        let exp10 = full_point.saturating_add(exponent).saturating_sub(19);
        if let Some(lower) = go_json_eisel64(short, exp10) {
            if !short_sticky || go_json_eisel64(short + 1, exp10) == Some(lower) {
                return if neg { -lower } else { lower };
            }
        }
    }

    let point = kept_point.saturating_add(exponent);
    if point > 310 { return if neg { f64::NEG_INFINITY } else { f64::INFINITY }; }
    if point < -330 { return if neg { -0.0 } else { 0.0 }; }
    // Binary64 rounding boundaries have fewer than 800 significant
    // decimal digits: even a subnormal midpoint is m*2^-1075 with at
    // most 54 bits in m. Appending one sticky digit keeps the same side
    // of every midpoint, including exact ties and the overflow boundary.
    let retained = total.min(KEEP as i64) as usize;
    let mut normalized = String::with_capacity(KEEP + 12);
    if neg { normalized.push('-'); }
    normalized.push_str(std::str::from_utf8(&digits[..retained]).expect("ASCII digits"));
    if sticky { normalized.push('1'); }
    normalized.push('e');
    normalized.push_str(&(point - retained as i64 - i64::from(sticky)).to_string());
    normalized.parse().expect("conditioned decimal")
}

fn parse_any(bytes: &[u8]) -> AnyResult<AnyValue> {
    enum Frame {
        Array { path_len: usize, values: Vec<usize> },
        Object { path_len: usize, key: Vec<u8>, values: BTreeMap<Vec<u8>,usize> },
    }
    let mut d=Reader { input:bytes, i:0 };
    d.space();
    let root_offset = d.i;
    let mut arena=AnyArena(vec![AnyNode::Nil]);
    let mut stack=Vec::new();
    // Each frame stores only the length of its container pointer. The live
    // pointer is extended on descent and truncated before processing siblings.
    let mut path = Vec::new();
    'element: loop {
        let mut node = match d.peek() {
            // The destination is a map: Go refuses at the opening bracket,
            // without inspecting malformed, duplicate, or overflow children.
            Some(b'[') if stack.is_empty() =>
                return Err(incompatible_root("array", root_offset)),
            Some(b'[') => {
                if stack.len() >= 10000 { return Err(d.syntax("exceeded max depth", &path, d.i)); }
                d.i+=1;
                if !d.eat(b']') {
                    if matches!(d.peek(),None|Some(b':'|b',')) {
                        return Err(d.bad("at start of value",&path,d.i));
                    }
                    stack.push(Frame::Array { path_len: path.len(), values: Vec::new() });
                    push_pointer_token(&mut path, b"0");
                    continue 'element;
                }
                AnyNode::List(Vec::new())
            },
            Some(b'{') => {
                if stack.len() >= 10000 { return Err(d.syntax("exceeded max depth", &path, d.i)); }
                d.i+=1;
                let values=BTreeMap::new();
                if !d.eat(b'}') {
                    let key=d.strict_name(&path, &values, stack.is_empty())?;
                    let path_len = path.len();
                    push_pointer_token(&mut path, &key);
                    if !d.eat(b':') { return Err(d.bad("after object name (expecting ':')", &path, d.i)); }
                    stack.push(Frame::Object { path_len, key, values });
                    continue 'element;
                }
                AnyNode::Map(values)
            },
            Some(b'n') => {d.strict_literal(b"null",&path)?; AnyNode::Nil},
            Some(b't') => {d.strict_literal(b"true",&path)?; AnyNode::Bool(true)},
            Some(b'f') => {d.strict_literal(b"false",&path)?; AnyNode::Bool(false)},
            Some(b'"') => AnyNode::Text(Str::new(&d.text_diagnostic(&path)?)),
            Some(b'-' | b'0'..=b'9') => {
                let buf = d.number_diagnostic(&path)?;
                let n = go_json_f64(buf);
                if n.is_infinite() && !stack.is_empty() {
                    let mut err = b"json: cannot unmarshal JSON number".to_vec();
                    // Go 1.26.3 SemanticError omits JSONValue at 100 wire bytes.
                    if buf.len() < 100 {
                        err.push(b' ');
                        err.extend_from_slice(buf);
                    }
                    err.extend_from_slice(b" into Go float64");
                    if !path.is_empty() {
                        err.extend_from_slice(b" within ");
                        err.extend(crate::go_string::go_quote(&Str::new(&truncate_pointer(&path))));
                    }
                    err.extend_from_slice(b": value out of range");
                    return Err(err);
                }
                AnyNode::Float(n)
            },
            Some(b']') => {
                if let Some(Frame::Object { path_len, .. }) = stack.last() {
                    return Err(d.bad("after object value (expecting ',' or '}')", &path[..*path_len], d.i));
                }
                return Err(d.bad("at start of value", &path, d.i));
            }
            _ => return Err(d.bad("at start of value", &path, d.i)),
        };
        loop {
            let Some(frame)=stack.pop() else {
                let wrong=match &node {
                    AnyNode::List(_) => unreachable!("root array is refused before parsing its contents"),
                    AnyNode::Bool(_) => "boolean",
                    AnyNode::Text(_) => "string", AnyNode::Float(_) => "number",
                    AnyNode::Nil | AnyNode::Map(_) => "",
                };
                if !wrong.is_empty() { return Err(incompatible_root(wrong, root_offset)); }
                if d.peek().is_some() { return Err(d.bad("after top-level value",&[],d.i)); }
                let at = if matches!(&node, AnyNode::Nil) { 0 } else { arena.push(node) };
                return Ok(AnyValue { arena:Rc::new(arena), at });
            };
            let child=arena.push(node);
            match frame {
                Frame::Array { path_len, mut values } => {
                    path.truncate(path_len);
                    values.push(child);
                    if d.eat(b']') { node=AnyNode::List(values); continue; }
                    let comma=d.i;
                    if !d.eat(b',') {
                        let what = if d.colon_before_close() { "at start of value" }
                                   else { "after array element (expecting ',' or ']')" };
                        return Err(d.bad(what,&path,d.i));
                    }
                    match d.peek() {
                        Some(b']' | b'}') => return Err(d.bad("at start of value",&path,comma)),
                        None => return Err(d.bad("at start of value",&path,d.i)),
                        _ => {},
                    }
                    push_pointer_token(&mut path, values.len().to_string().as_bytes());
                    stack.push(Frame::Array { path_len, values });
                },
                Frame::Object { path_len, key, mut values } => {
                    path.truncate(path_len);
                    values.insert(key,child);
                    if d.eat(b'}') { node=AnyNode::Map(values);continue; }
                    let comma=d.i;
                    if !d.eat(b',') {
                        if d.colon_before_close() {
                            return Err(d.bad("at start of value",&path,d.i));
                        }
                        let ptr = if d.peek() == Some(b']') {
                            path.rsplitn(2, |&c| c == b'/').nth(1).unwrap_or(&[])
                        } else { &path };
                        return Err(d.bad("after object value (expecting ',' or '}')",ptr,d.i));
                    }
                    if matches!(d.peek(), Some(b'}' | b']')) { return Err(d.bad("at start of value",&path,comma)); }
                    let key=d.strict_name(&path, &values, stack.is_empty())?;
                    push_pointer_token(&mut path, &key);
                    if !d.eat(b':') { return Err(d.bad("after object name (expecting ':')",&path,d.i)); }
                    stack.push(Frame::Object { path_len, key, values });
                },
            }
            continue 'element;
        }
    }
}

pub(crate) fn object_or_panic(data: Slice<u8>) -> AnyValue {
    data.with_values(|input| parse_any(input).unwrap_or_else(|err| terminal_json_panic(&err)))
}
