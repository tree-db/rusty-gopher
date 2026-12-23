// Held finite Go regexp subset over regex-lite 0.1.8 (upstream regex
// tag 1.12.2). No external execution, no claim of full regexp parity.
// The actual selected GoJQ source calls Compile, Split, two capture-index
// methods and SubexpNames only. Complete physical ownership and a pinned
// offline crate bundle are required before emission.
//
// The front end accepts a bounded, explicit Go syntax subset. Do not
// convert an unproved dialect/backend disagreement into a Go syntax error.
use crate::go_slice::Slice;
use crate::go_string::{raw_rune, Str};
use regex_lite::{Regex, RegexBuilder};
use std::fmt::Write;

const MAX_PATTERN_BYTES: usize = 4096;
const MAX_GROUPS: usize = 32;
const MAX_SOURCE_BYTES: usize = 1 << 20;
const MAX_CLASS_SCALARS: u32 = 1024;

#[derive(Clone, Debug, PartialEq, Eq)]
pub(crate) enum CompileFault {
    // Only errors proved from pinned Go regexp/syntax source are eligible
    // for the normal returned Go error carrier.
    GoSyntax { code: &'static str, fragment: Vec<u8> },
    OutsideProfile(&'static str),
    BackendMismatch,
}

impl CompileFault {
    pub(crate) fn syntax_error_text(&self)->Option<Str>{
        let Self::GoSyntax {code,fragment}=self else {return None};
        // Go regexp/syntax.Error.Error concatenates raw expression bytes
        // between grave accents; no host Debug or escaping policy.
        let mut out=b"error parsing regexp: ".to_vec();
        out.extend_from_slice(code.as_bytes());
        out.extend_from_slice(b": ");
        out.push(96);
        out.extend_from_slice(fragment);
        out.push(96);
        Some(Str::new(&out))
    }
}

// Unequal or unsupported dialect is a profile refusal, never a fabricated
// Go error or recoverable Go panic payload. The explicit bounded profile
// must be selected by the enclosing command before this can be emitted.
pub(crate) fn refuse(fault: CompileFault)->! {
    match fault {
        CompileFault::OutsideProfile(reason)=>panic!("unsupported native regexp profile: {}",reason),
        _=>panic!("native regexp backend or ownership differed from its checked profile"),
    }
}

type Fold = fn(i32) -> i32;

fn outside(why: &'static str) -> CompileFault {
    CompileFault::OutsideProfile(why)
}

struct Front<'a> {
    pattern: &'a str,
    at: usize,
    insensitive: bool,
    dotall: bool,
    depth: usize,
    names: Vec<Str>,
    fold: Fold,
    converted: String,
}

impl<'a> Front<'a> {
    fn peek(&self) -> Option<char> {
        self.pattern[self.at..].chars().next()
    }
    fn eat(&mut self, c: char) -> bool {
        if self.peek() == Some(c) { self.at += c.len_utf8(); true } else { false }
    }
    fn take(&mut self) -> Option<char> {
        let c = self.peek()?;
        self.at += c.len_utf8();
        Some(c)
    }
    fn bytes_prefix(&mut self, s: &str) -> bool {
        if self.pattern[self.at..].starts_with(s) { self.at += s.len(); true } else { false }
    }
    fn append_scalar(&mut self, c: char) {
        // Emit only explicit scalar hex escapes. Literal Unicode and
        // punctuation never acquire another Rust regexp syntax meaning.
        write!(&mut self.converted, "\\x{{{:x}}}", c as u32).unwrap();
    }
    fn fold_cycle(&self, c: char, out: &mut Vec<char>) -> Result<(), CompileFault> {
        out.push(c);
        if !self.insensitive { return Ok(()); }
        let start = c as i32;
        let mut current = (self.fold)(start);
        // The complete Go SimpleFold table is a set of disjoint finite
        // one-rune cycles. Reject a changed or unproved table rather than
        // silently choosing a host Unicode version.
        for _ in 0..32 {
            if current == start { return Ok(()); }
            let next = char::from_u32(current as u32).ok_or(CompileFault::BackendMismatch)?;
            out.push(next);
            current = (self.fold)(current);
        }
        Err(CompileFault::BackendMismatch)
    }
    fn literal(&mut self, c: char) -> Result<(), CompileFault> {
        if !self.insensitive {
            self.append_scalar(c);
            return Ok(());
        }
        let mut set = Vec::new();
        self.fold_cycle(c, &mut set)?;
        set.sort_unstable();
        set.dedup();
        if set.len() == 1 {
            self.append_scalar(set[0]);
        } else {
            self.converted.push('[');
            for item in set { self.append_scalar(item); }
            self.converted.push(']');
        }
        Ok(())
    }
    fn scalar_set(&mut self, mut set: Vec<char>, negate: bool) {
        set.sort_unstable();
        set.dedup();
        self.converted.push('[');
        if negate { self.converted.push('^'); }
        for item in set { self.append_scalar(item); }
        self.converted.push(']');
    }
    fn class_chars(&mut self, initial: &[char], negate: bool) -> Result<(), CompileFault> {
        let mut set = Vec::new();
        for &c in initial { self.fold_cycle(c, &mut set)?; }
        self.scalar_set(set, negate);
        Ok(())
    }
    fn escape_literal(&mut self) -> Result<char, CompileFault> {
        match self.take() {
            Some('a') => Ok('\u{7}'),
            Some('f') => Ok('\u{c}'),
            Some('n') => Ok('\n'),
            Some('r') => Ok('\r'),
            Some('t') => Ok('\t'),
            Some('v') => Ok('\u{b}'),
            Some(c @ ('\\' | '.' | '^' | '$' | '|' | '?' | '*' | '+' |
                      '(' | ')' | '[' | ']' | '{' | '}' | '-')) => Ok(c),
            _ => Err(outside("unproved Go escape in this scope")),
        }
    }
    fn class_scalar(&mut self) -> Result<char, CompileFault> {
        if self.eat('\\') { return self.escape_literal(); }
        match self.take() {
            Some('[') | Some(']') | None => Err(outside("unproved Go character class syntax")),
            Some(c) => Ok(c),
        }
    }
    fn character_class(&mut self, begin: usize) -> Result<(), CompileFault> {
        // The original GoJQ invalid regexp test is the literal "[". Its
        // exact syntax.Error code and expression bytes are retained.
        if self.at == self.pattern.len() && self.pattern[begin..].as_bytes() == b"[" {
            return Err(CompileFault::GoSyntax {
                code: "missing closing ]",
                fragment: b"[".to_vec(),
            });
        }
        let negate = self.eat('^');
        let mut set = Vec::new();
        let mut ranges: Vec<(char,char)> = Vec::new();
        let mut items = 0usize;
        loop {
            if self.eat(']') {
                // The first ']' has special Go literal semantics. This
                // restricted grammar refuses it rather than misparsing.
                if items == 0 { return Err(outside("initial closing class bracket")); }
                break;
            }
            if self.peek().is_none() { return Err(outside("unproved missing class bracket")); }
            let lo = self.class_scalar()?;
            let mut hi = lo;
            if self.eat('-') {
                if self.peek() == Some(']') {
                    // Go literal trailing '-' in a bracket expression.
                    self.fold_cycle(lo, &mut set)?;
                    self.fold_cycle('-', &mut set)?;
                    items += 2;
                    continue;
                }
                hi = self.class_scalar()?;
                if hi < lo { return Err(outside("unproved reversed Go class range")); }
            }
            if self.insensitive {
                if hi as u32 - lo as u32 > MAX_CLASS_SCALARS {
                    return Err(outside("casefold character range exceeds this profile"));
                }
                for r in lo as u32..=hi as u32 {
                    if let Some(c) = char::from_u32(r) { self.fold_cycle(c, &mut set)?; }
                }
            } else {
                ranges.push((lo,hi));
            }
            items += 1;
            if items > MAX_PATTERN_BYTES { return Err(outside("character class exceeds this profile")); }
        }
        self.converted.push('[');
        if negate { self.converted.push('^'); }
        set.sort_unstable();
        set.dedup();
        for c in set { self.append_scalar(c); }
        for (lo,hi) in ranges {
            self.append_scalar(lo);
            if lo != hi {
                self.converted.push('-');
                self.append_scalar(hi);
            }
        }
        self.converted.push(']');
        Ok(())
    }
    fn escape_atom(&mut self) -> Result<bool, CompileFault> {
        let c = self.peek().ok_or_else(|| outside("unproved trailing Go escape"))?;
        match c {
            'A' | 'z' | 'b' | 'B' => {
                self.take();
                self.converted.push('\\');
                self.converted.push(c);
                Ok(false)
            }
            'd' | 'D' | 'w' | 'W' | 's' | 'S' => {
                self.take();
                let mut chars = Vec::new();
                match c.to_ascii_lowercase() {
                    'd' => chars.extend('0'..='9'),
                    'w' => {
                        chars.extend('0'..='9'); chars.extend('A'..='Z');
                        chars.extend('a'..='z'); chars.push('_');
                    }
                    // Go Perl \s deliberately does not contain VT.
                    's' => chars.extend(['\t','\n','\u{c}','\r',' ']),
                    _ => unreachable!(),
                }
                self.class_chars(&chars,c.is_ascii_uppercase())?;
                Ok(true)
            }
            _ => {
                let literal = self.escape_literal()?;
                self.literal(literal)?;
                Ok(true)
            }
        }
    }
    fn atom(&mut self) -> Result<bool, CompileFault> {
        let begin = self.at;
        match self.take().ok_or_else(|| outside("missing Go atom"))? {
            '.' => {
                if self.dotall { self.converted.push_str("(?s:.)"); }
                else { self.converted.push('.'); }
                Ok(true)
            }
            '^' => { self.converted.push_str("\\A"); Ok(false) }
            '$' => { self.converted.push_str("\\z"); Ok(false) }
            '\\' => self.escape_atom(),
            '[' => { self.character_class(begin)?; Ok(true) }
            '(' => {
                if self.depth >= MAX_GROUPS { return Err(outside("capture nesting exceeds this profile")); }
                let mut no_capture = false;
                let mut capture_name = String::new();
                if self.bytes_prefix("?:") {
                    no_capture = true;
                } else if self.bytes_prefix("?P<") {
                    let start = self.at;
                    while let Some(c) = self.peek() {
                        if c == '>' { break; }
                        if !c.is_ascii_alphanumeric() && c != '_' { return Err(outside("unproved Go capture name")); }
                        self.take();
                    }
                    if start == self.at || !self.eat('>') { return Err(outside("unproved Go capture name")); }
                    capture_name.push_str(&self.pattern[start..self.at-1]);
                } else if self.peek() == Some('?') {
                    return Err(outside("unproved Go inline group flags or syntax"));
                }
                // Strip capture names only from the backend pattern.
                // Ordered original names (including duplicate names) stay
                // on this compiled owner, not Rust's name policy.
                if no_capture { self.converted.push_str("(?:"); }
                else {
                    if self.names.len() > MAX_GROUPS { return Err(outside("capture count exceeds this profile")); }
                    self.names.push(Str::new(capture_name.as_bytes()));
                    self.converted.push('(');
                }
                self.depth += 1;
                self.alternation()?;
                self.depth -= 1;
                if !self.eat(')') { return Err(outside("unproved unclosed Go group")); }
                self.converted.push(')');
                Ok(true)
            }
            c @ ('?' | '*' | '+' | ')' | '|' | '{' | '}') => {
                let _ = c;
                Err(outside("unproved Go quantifier/atom syntax"))
            }
            c => { self.literal(c)?; Ok(true) }
        }
    }
    fn repeat_number(&mut self)->Result<u32,CompileFault>{
        let start=self.at;
        let mut n=0u32;
        while let Some(c)=self.peek() {
            if !c.is_ascii_digit(){break;}
            if self.at>start&&self.pattern.as_bytes()[start]==b'0' {
                return Err(outside("Go repeat count has leading zero"));
            }
            self.take();
            n=n.checked_mul(10).and_then(|v|v.checked_add(c as u32-'0' as u32))
                .ok_or_else(||outside("Go repeat count exceeds this profile"))?;
            if n>1000{return Err(outside("Go repeat count outside canonical bound"));}
        }
        if self.at==start {return Err(outside("unproved Go repeat syntax"));}
        Ok(n)
    }
    fn counted(&mut self)->Result<(),CompileFault>{
        if !self.eat('{'){return Err(CompileFault::BackendMismatch);}
        let low=self.repeat_number()?;
        if self.eat('}') {
            write!(&mut self.converted,"{{{low}}}").unwrap();
        }else if self.eat(','){
            if self.eat('}') {
                write!(&mut self.converted,"{{{low},}}").unwrap();
            }else{
                let high=self.repeat_number()?;
                if high<low||!self.eat('}') {return Err(outside("unproved Go repeat range"));}
                write!(&mut self.converted,"{{{low},{high}}}").unwrap();
            }
        }else{return Err(outside("unproved Go repeat syntax"));}
        if self.eat('?'){self.converted.push('?');}
        Ok(())
    }
    fn sequence(&mut self) -> Result<(), CompileFault> {
        while let Some(c) = self.peek() {
            if c == ')' || c == '|' { break; }
            let repeatable = self.atom()?;
            if let Some(op @ ('?' | '*' | '+')) = self.peek() {
                if !repeatable { return Err(outside("quantified assertion outside this profile")); }
                self.take();
                self.converted.push(op);
                if self.eat('?') { self.converted.push('?'); }
            } else if self.peek()==Some('{') {
                if !repeatable {return Err(outside("counted assertion outside this profile"));}
                self.counted()?;
            }
        }
        Ok(())
    }
    fn alternation(&mut self) -> Result<(), CompileFault> {
        self.sequence()?;
        while self.eat('|') {
            self.converted.push('|');
            self.sequence()?;
        }
        Ok(())
    }
    fn finish(mut self) -> Result<(String, Vec<Str>), CompileFault> {
        // Original compileRegexp injects (?i) and (?s), not (?m).
        // The same Go spelling is also accepted when passed directly.
        loop {
            if self.bytes_prefix("(?i)") { self.insensitive = true; }
            else if self.bytes_prefix("(?s)") { self.dotall = true; }
            else { break; }
        }
        self.alternation()?;
        if self.at != self.pattern.len() { return Err(outside("unproved trailing Go group syntax")); }
        Ok((self.converted,self.names))
    }
}

#[derive(Clone)]
pub(crate) struct Compiled {
    re: Regex,
    names: Vec<Str>,
    source_nonempty: bool,
}

pub(crate) fn compile(pattern: Str, fold: Fold) -> Result<Compiled, CompileFault> {
    let raw = pattern.bytes();
    if raw.len() > MAX_PATTERN_BYTES { return Err(outside("pattern exceeds this profile")); }
    let text = std::str::from_utf8(raw).map_err(|_| outside("invalid UTF-8 pattern is outside this profile"))?;
    let front = Front { pattern:text, at:0, insensitive:false, dotall:false,
        depth:0, names:vec![Str::default()], fold, converted:String::new() };
    let (converted,names)=front.finish()?;
    let re=RegexBuilder::new(&converted)
        .size_limit(1 << 20).nest_limit(64).build()
        .map_err(|_| CompileFault::BackendMismatch)?;
    if re.captures_len()!=names.len() { return Err(CompileFault::BackendMismatch); }
    Ok(Compiled {re,names,source_nonempty:!raw.is_empty()})
}

// Rust regex-lite searches valid UTF-8. Go searches raw byte strings and
// treats EACH malformed byte as RuneError (width one). Keep original and
// normalized boundary ordinals, so no Go capture offset is a normalized
// UTF-8 index and no capture is returned as replacement text.
struct InputMap {
    text: String,
    boundaries: Vec<(usize,usize)>, // normalized byte -> original byte
}

impl InputMap {
    fn new(raw: &[u8]) -> Result<Self, CompileFault> {
        if raw.len()>MAX_SOURCE_BYTES { return Err(outside("haystack exceeds this profile")); }
        let mut text=String::new();
        let mut boundaries=Vec::new();
        let mut pos=0usize;
        while pos<raw.len() {
            boundaries.push((text.len(),pos));
            let (r,width)=raw_rune(&raw[pos..]);
            if width==0||width>raw.len()-pos { return Err(CompileFault::BackendMismatch); }
            let ch=char::from_u32(r as u32).ok_or(CompileFault::BackendMismatch)?;
            text.push(ch);
            pos+=width;
        }
        boundaries.push((text.len(),raw.len()));
        Ok(Self{text,boundaries})
    }
    fn normalized(&self, original: usize) -> Result<usize,CompileFault> {
        self.boundaries.binary_search_by_key(&original,|&(_,b)|b)
            .map(|i|self.boundaries[i].0).map_err(|_|CompileFault::BackendMismatch)
    }
    fn original(&self, normalized: usize) -> Result<usize,CompileFault> {
        self.boundaries.binary_search_by_key(&normalized,|&(b,_)|b)
            .map(|i|self.boundaries[i].1).map_err(|_|CompileFault::BackendMismatch)
    }
}

impl Compiled {
    fn one(&self, input: &InputMap, start: usize) -> Result<Option<Vec<i64>>,CompileFault> {
        let offset=input.normalized(start)?;
        let Some(caps)=self.re.captures_at(&input.text,offset) else {return Ok(None)};
        let mut pairs=Vec::with_capacity(self.names.len()*2);
        for slot in 0..self.names.len() {
            if let Some(m)=caps.get(slot) {
                pairs.push(input.original(m.start())? as i64);
                pairs.push(input.original(m.end())? as i64);
            } else {
                // Exact Go regexp.pad absent-capture pair.
                pairs.extend([-1,-1]);
            }
        }
        if pairs.len()<2||pairs[0]<(start as i64)||pairs[1]<pairs[0] {
            return Err(CompileFault::BackendMismatch);
        }
        Ok(Some(pairs))
    }
    fn all(&self, raw:&[u8], limit:i64) -> Result<Vec<Vec<i64>>,CompileFault> {
        let input=InputMap::new(raw)?;
        let n=if limit<0 {raw.len()+1} else {usize::try_from(limit).unwrap_or(usize::MAX)};
        let mut pos=0usize;
        let mut prev_match_end=None;
        let mut result=Vec::new();
        while result.len()<n&&pos<=raw.len() {
            let Some(caps)=self.one(&input,pos)? else {break};
            let begin=usize::try_from(caps[0]).map_err(|_|CompileFault::BackendMismatch)?;
            let end=usize::try_from(caps[1]).map_err(|_|CompileFault::BackendMismatch)?;
            let mut accept=true;
            // Exact Go regexp.allMatches chronology, including an empty
            // match at the previous match's end and raw rune advancement.
            if end==pos {
                if prev_match_end==Some(begin) { accept=false; }
                if pos<raw.len() {
                    let (_,width)=raw_rune(&raw[pos..]);
                    if width==0||width>raw.len()-pos {return Err(CompileFault::BackendMismatch);}
                    pos+=width;
                } else { pos=raw.len()+1; }
            } else { pos=end; }
            prev_match_end=Some(end);
            if accept {result.push(caps);}
        }
        Ok(result)
    }
    pub(crate) fn find_string_submatch_index(&self,s:Str)->Result<Slice<i64>,CompileFault>{
        let input=InputMap::new(s.bytes())?;
        Ok(match self.one(&input,0)? {
            Some(captures)=>Slice::literal(captures),
            None=>Slice::default(),
        })
    }
    pub(crate) fn find_all_string_submatch_index(&self,s:Str,n:i64)->Result<Slice<Slice<i64>>,CompileFault>{
        let rows=self.all(s.bytes(),n)?;
        if rows.is_empty(){return Ok(Slice::default());}
        // This actual GoJQ call only observes length and range rows.
        // A mutable regexp return capacity/alias API is NOT established.
        Ok(Slice::literal(rows.into_iter().map(Slice::literal).collect()))
    }
    pub(crate) fn subexp_names(&self)->Slice<Str>{
        // Actual unchanged caller reads this once by index and never
        // mutates or retains the Go regexp's subexpNames backing.
        Slice::literal(self.names.clone())
    }
    pub(crate) fn split(&self,s:Str,n:i64)->Result<Slice<Str>,CompileFault>{
        if n==0{return Ok(Slice::default());}
        let raw=s.bytes();
        if self.source_nonempty&&raw.is_empty(){return Ok(Slice::literal(vec![Str::default()]));}
        let matches=self.all(raw,n)?;
        let mut out=Vec::new();
        let mut beg=0usize;
        let mut end=0usize;
        for m in matches{
            if n>0&&out.len()>=usize::try_from(n-1).unwrap_or(usize::MAX){break;}
            end=usize::try_from(m[0]).map_err(|_|CompileFault::BackendMismatch)?;
            let match_end=usize::try_from(m[1]).map_err(|_|CompileFault::BackendMismatch)?;
            if match_end!=0 {
                if beg>end||end>raw.len(){return Err(CompileFault::BackendMismatch);}
                out.push(Str::new(&raw[beg..end]));
            }
            beg=match_end;
        }
        if end!=raw.len() {
            if beg>raw.len(){return Err(CompileFault::BackendMismatch);}
            out.push(Str::new(&raw[beg..]));
        }
        Ok(Slice::literal(out))
    }
}
