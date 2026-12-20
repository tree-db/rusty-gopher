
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
            terminal_any_panic(&self.assertion_error("[]interface {}"));
        }
        self
    }

    pub(crate) fn index(&self, idx: i64) -> Self {
        if let AnyNode::List(nodes) = &self.arena.0[self.at] {
            if let Some(&v) = usize::try_from(idx).ok().and_then(|i| nodes.get(i)) { return self.child(v); }
            // Go's negative-index form omits the length.
            let detail = if idx < 0 {
                format!("runtime error: index out of range [{idx}]")
            } else {
                format!("runtime error: index out of range [{idx}] with length {}", nodes.len())
            };
            terminal_any_panic(detail.as_bytes());
        }
        unreachable!("only a previously checked JSON list reaches this operation")
    }

    pub(crate) fn want_float(self) -> f64 {
        if let AnyNode::Float(f) = self.arena.0[self.at] { return f; }
        terminal_any_panic(&self.assertion_error("float64"))
    }

    pub(crate) fn want_string(self) -> Str {
        if let AnyNode::Text(s) = &self.arena.0[self.at] { return s.clone(); }
        terminal_any_panic(&self.assertion_error("string"))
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

fn terminal_any_panic(err: &[u8]) -> ! {
    use std::io::Write as _;
    let _ = std::io::stdout().lock().flush();
    let mut stderr = std::io::stderr().lock();
    let _ = stderr.write_all(b"panic: ");
    for (i, part) in err.split(|&c| c == b'\n').enumerate() {
        if i != 0 { let _ = stderr.write_all(b"\n\t"); }
        let _ = stderr.write_all(part);
    }
    let _ = stderr.write_all(b"\n");
    let _ = stderr.flush();
    std::process::exit(2)
}

type AnyResult<T> = Result<T, Vec<u8>>;

impl Reader<'_> {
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
            Ok(s) if !s.chars().any(|c| c.is_whitespace() || c.is_control() || c == '\u{fffd}' || c == '`') => format!("`{s}`"),
            _ => String::from_utf8(crate::go_string::go_quote(&Str::new(bytes))).expect("quoted Go text is valid"),
        };
        let label=if bytes.len()>6 {"surrogate pair"} else {"escape sequence"};
        self.syntax(&format!("invalid {label} {escaped} in string"), ptr, at)
    }

    fn strict_name(&mut self, ptr: &[u8], names: &BTreeMap<Vec<u8>,usize>) -> AnyResult<Vec<u8>> {
        self.space();
        let Some(b) = self.peek() else { return Err(self.syntax("unexpected EOF", ptr, self.i)); };
        if b != b'"' {
            let start=self.i;
            match b {
                b'n' => self.strict_literal(b"null",ptr)?,
                b't' => self.strict_literal(b"true",ptr)?,
                b'f' => self.strict_literal(b"false",ptr)?,
                b'-' | b'0'..=b'9' => { if self.number().is_err() { return Err(self.bad("in number (expecting digit)",ptr,self.i)); } },
                b'[' | b'{' => {},
                _ => return Err(self.bad("at start of value",ptr,self.i)),
            }
            return Err(self.syntax("object member name must be a string",ptr,start));
        }
        let key = self.text_diagnostic(ptr)?;
        if names.contains_key(&key) {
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

fn parse_any(bytes: &[u8]) -> AnyResult<AnyValue> {
    enum Frame {
        Array { path_len: usize, values: Vec<usize> },
        Object { path_len: usize, key: Vec<u8>, values: BTreeMap<Vec<u8>,usize> },
    }
    let mut d=Reader { input:bytes, i:0 };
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
                return Err(b"json: cannot unmarshal JSON array into Go map[string]interface {}".to_vec()),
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
                    let key=d.strict_name(&path,&values)?;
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
                let start=d.i;
                let buf = match d.number() {
                    Ok(b) => b,
                    Err(()) if d.i==d.input.len() => return Err(d.syntax("unexpected EOF",&path,start)),
                    Err(()) => return Err(d.bad("in number (expecting digit)", &path, d.i)),
                };
                let token=std::str::from_utf8(buf).expect("ASCII numeric token");
                let n=token.parse::<f64>().expect("lexically valid JSON number");
                if n.is_infinite() && !stack.is_empty() {
                    let mut err=format!("json: cannot unmarshal JSON number {token} into Go float64").into_bytes();
                    if !path.is_empty() {
                        err.extend_from_slice(b" within ");
                        err.extend(crate::go_string::go_quote(&Str::new(&truncate_pointer(&path))));
                    }
                    err.extend_from_slice(b": value out of range");
                    return Err(err);
                }
                AnyNode::Float(n)
            },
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
                if !wrong.is_empty() { return Err(format!("json: cannot unmarshal JSON {wrong} into Go map[string]interface {{}}").into_bytes()); }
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
                    if !d.eat(b',') { return Err(d.bad("after array element (expecting ',' or ']')",&path,d.i)); }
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
                        let ptr = if d.peek() == Some(b']') {
                            path.rsplitn(2, |&c| c == b'/').nth(1).unwrap_or(&[])
                        } else { &path };
                        return Err(d.bad("after object value (expecting ',' or '}')",ptr,d.i));
                    }
                    if matches!(d.peek(), Some(b'}' | b']')) { return Err(d.bad("at start of value",&path,comma)); }
                    let key=d.strict_name(&path,&values)?;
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
    data.with_values(|input| parse_any(input).unwrap_or_else(|err| terminal_any_panic(&err)))
}
