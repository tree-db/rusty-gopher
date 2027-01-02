// Private prospective generic finite ordinary command representation. Source/IR startup ownership and linkage are separate.
// Source model: Go 1.26.3 flag/flag.go (Go BSD license).
use crate::go_memory::{Ptr, Slice};

type Raw = Vec<u8>;
#[derive(Debug, PartialEq, Eq)]
pub(crate) enum ParseStop {
    Done,
    Help,
    BadSyntax(Raw),
    Unknown(Raw),
    MissingValue(Raw),
    InvalidBool { name: Raw, raw: Raw },
}
enum EntryValue {
    Bool { default: bool, slot: Ptr<bool> },
    String { default: Raw, slot: Ptr<Raw> },
}
struct Entry {
    name: Raw,
    usage: Raw,
    value: EntryValue,
    actual: bool,
}
#[derive(Clone)]
enum UsageDefault { Bool(bool), String(Raw) }
struct UsageRow { name: Raw, usage: Raw, default: UsageDefault }
pub(crate) struct BoolCommandLine {
    initial_name: Raw,
    entries: Vec<Entry>,
    args: Slice<Raw>,
    parsed: bool,
}
impl BoolCommandLine {
    // Call only from an independently ordered stock startup action. The
    // supplied header is the SAME sampled canonical os.Args backing used
    // by all ordinary generated loads. No environment access here.
    pub(crate) fn initialize(argv: &Slice<Raw>) -> Self {
        Self {
            initial_name: if argv.len() == 0 { Vec::new() } else { argv.get(0) },
            entries: Vec::new(),
            args: Slice::default(),
            parsed: false,
        }
    }
    pub(crate) fn initial_name(&self) -> Raw { self.initial_name.clone() }
    // Usage is the canonical default global closure, not defaultUsage.
    // It samples the current os.Args[0] at use, not the initial name.
    pub(crate) fn usage_name(&self, argv: &Slice<Raw>) -> Raw { argv.get(0) }
    // Finite checked canonical registrations; duplicate/invalid names
    // are excluded by the source owner. No borrowed argv/host IO or
    // arbitrary Flag.Value/Set/Usage rebinding is represented here.
    fn valid_name(&self, name: &[u8]) -> bool {
        !name.is_empty() && name[0] != b'-' && !name.contains(&b'=') &&
            !self.entries.iter().any(|entry| entry.name.as_slice() == name)
    }
    pub(crate) fn bool(&mut self, name: Raw, default: bool, usage: Raw) -> Ptr<bool> {
        assert!(self.valid_name(&name));
        let slot = Ptr::new(default);
        self.entries.push(Entry { name, usage, value: EntryValue::Bool { default, slot: slot.clone() }, actual: false });
        slot
    }
    pub(crate) fn string(&mut self, name: Raw, default: Raw, usage: Raw) -> Ptr<Raw> {
        assert!(self.valid_name(&name));
        let slot = Ptr::new(default.clone());
        self.entries.push(Entry { name, usage, value: EntryValue::String { default, slot: slot.clone() }, actual: false });
        slot
    }
    // The effect layer owns printing/help/exit/panic and allocation policy;
    // this bounded transition never performs IO or claims those effects.
    pub(crate) fn parse(&mut self, argv: &Slice<Raw>) -> ParseStop {
        // Top-level Parse: canonical os.Args[1:], including bounds failure,
        // not fresh host argv, not flag.Args(), not an owned Vec tail.
        let tail = argv.view(Some(1), None, None);
        self.parsed = true;
        self.args = tail;
        loop {
            if self.args.len() == 0 { return ParseStop::Done; }
            let token = self.args.get(0);
            if token.len() < 2 || token[0] != b'-' { return ParseStop::Done; }
            let n = if token[1] == b'-' { 2 } else { 1 };
            if n == 2 && token.len() == 2 {
                self.args = self.args.view(Some(1), None, None);
                return ParseStop::Done;
            }
            let content = &token[n..];
            if content.is_empty() || content[0] == b'-' || content[0] == b'=' {
                return ParseStop::BadSyntax(token);
            }
            self.args = self.args.view(Some(1), None, None);
            let eq = content.iter().position(|&b| b == b'=');
            let name = &content[..eq.unwrap_or(content.len())];
            let entry = match self.entries.iter_mut().find(|entry| entry.name.as_slice() == name) {
                Some(entry) => entry,
                None => return if name == b"help" || name == b"h" {
                    ParseStop::Help
                } else {
                    ParseStop::Unknown(name.to_vec())
                },
            };
            match &entry.value {
                EntryValue::Bool { slot, .. } => {
                    let raw = eq.map(|i| &content[i+1..]).unwrap_or(b"true");
                    let result = match raw {
                        b"1"|b"t"|b"T"|b"true"|b"TRUE"|b"True" => Some(true),
                        b"0"|b"f"|b"F"|b"false"|b"FALSE"|b"False" => Some(false),
                        _ => None,
                    };
                    // Go boolValue.Set writes false even on ParseBool failure.
                    slot.deref_place().store(result.unwrap_or(false));
                    if result.is_none() {
                        return ParseStop::InvalidBool { name: name.to_vec(), raw: raw.to_vec() };
                    }
                }
                EntryValue::String { slot, .. } => {
                    // The same actual residual header is consumed for a
                    // separate argument, even when the next token starts '-'.
                    let value = if let Some(i) = eq {
                        content[i+1..].to_vec()
                    } else if self.args.len() > 0 {
                        let value = self.args.get(0);
                        self.args = self.args.view(Some(1), None, None);
                        value
                    } else {
                        return ParseStop::MissingValue(name.to_vec());
                    };
                    slot.deref_place().store(value);
                }
            }
            entry.actual = true;
        }
    }
    pub(crate) fn tail(&self) -> Slice<Raw> { self.args.clone() }
}

#[cfg(test)]
mod tests {
    use super::*;
    fn argv(parts: &[&[u8]]) -> Slice<Raw> {
        Slice::literal(parts.iter().map(|s| s.to_vec()).collect())
    }
    #[test]
    fn same_canonical_backing_and_fresh_bool_slot() {
        let raw=argv(&[b"before",b"not-a-flag",b"rest"]);
        let alias=raw.clone();
        let mut command=BoolCommandLine::initialize(&raw);
        assert_eq!(command.initial_name().as_slice(),b"before");
        let retained=command.bool(b"q".to_vec(),false,b"toggle".to_vec());
        let local=retained.clone();
        assert!(local.same(&retained));
        assert!(!local.same(&Ptr::new(false)));
        assert!(!local.deref_place().load());
        alias.set(0,b"after".to_vec());
        alias.set(1,b"-q".to_vec());
        assert_eq!(command.initial_name().as_slice(),b"before");
        assert_eq!(command.usage_name(&raw).as_slice(),b"after");
        assert_eq!(command.parse(&raw),ParseStop::Done);
        assert!(local.deref_place().load());
        assert_eq!(raw.len(),3);
        assert_eq!(raw.get(1).as_slice(),b"-q");
        assert_eq!(command.tail().len(),1);
        assert_eq!(command.tail().get(0).as_slice(),b"rest");
        alias.set(2,b"changed".to_vec());
        assert_eq!(command.tail().get(0).as_slice(),b"changed");
        local.deref_place().store(false);
        let entry=&command.entries[0];
        match &entry.value {
            EntryValue::Bool { slot, default } => {
                assert!(slot.same(&retained));
                assert!(!slot.deref_place().load());
                assert!(!*default);
            }
            _ => panic!("different actual bool entry"),
        }
        assert!(entry.actual);
        assert_eq!(entry.usage.as_slice(),b"toggle");
    }
    #[test]
    fn canonical_single_bool_stop_rows() {
        let rows: &[(&[&[u8]],bool,&[&[u8]],ParseStop)] = &[
            (&[b"app",b"-q",b"false"],true,&[b"false"],ParseStop::Done),
            (&[b"app",b"-q=false"],false,&[],ParseStop::Done),
            (&[b"app",b"--",b"-q"],false,&[b"-q"],ParseStop::Done),
            (&[b"app",b"first",b"-q"],false,&[b"first",b"-q"],ParseStop::Done),
            (&[b"app",b"--q=TRUE",b"-q=0"],false,&[],ParseStop::Done),
            (&[b"app",b"-q",b"-q=not"],false,&[],ParseStop::InvalidBool{name:b"q".to_vec(),raw:b"not".to_vec()}),
            (&[b"app",b"---q"],false,&[b"---q"],ParseStop::BadSyntax(b"---q".to_vec())),
            (&[b"app",b"-h"],false,&[],ParseStop::Help),
            (&[b"app",b"-other"],false,&[],ParseStop::Unknown(b"other".to_vec())),
            (&[b"app",b"-",b"-q"],false,&[b"-",b"-q"],ParseStop::Done),
        ];
        for (parts,want,tail,stop) in rows {
            let a=argv(parts);
            let mut cmd=BoolCommandLine::initialize(&a);
            let q=cmd.bool(b"q".to_vec(),false,Vec::new());
            assert_eq!(&cmd.parse(&a),stop);
            assert_eq!(q.deref_place().load(),*want);
            assert_eq!(cmd.tail().to_vec(),tail.iter().map(|s|s.to_vec()).collect::<Vec<_>>());
            assert_eq!(a.to_vec(),parts.iter().map(|s|s.to_vec()).collect::<Vec<_>>());
            assert!(cmd.parsed);
        }
    }
    #[test]
    #[should_panic(expected="slice bounds out of range")]
    fn empty_argv_initializer_is_valid_but_parse_is_not() {
        let a=Slice::default();
        let mut cmd=BoolCommandLine::initialize(&a);
        assert!(cmd.initial_name().is_empty());
        let _=cmd.parse(&a);
    }
}


// Bounded process-global representation and typed failure continuation.
// This module deliberately does not touch host IO or process exit. The
// checked stock action and the checked inherited-stderr/exit owner must
// supply the SAME canonical os.Args header and the only admitted writer.
// No Go-visible flag.ErrHelp/errParse/errRange or arbitrary error object
// is returned across this provider. Distinct private identities remain.
use crate::go_fmt_scalar::{aggregate_quoted_string, Spec};

#[derive(Clone)]
struct FlagError { text: Raw }
type UsageCallable = crate::go_callable::Func<(), ()>;
struct FlagProcess {
    command: BoolCommandLine,
    // None denotes the authentic startup default, not a source-observable nil.
    // Only a checked ordinary named function assignment can replace it.
    usage: Option<UsageCallable>,
    err_help: Ptr<FlagError>,
    err_parse: Ptr<FlagError>,
    // The complete selected source declares this even where the
    // native bool-only linked image does not retain the static symbol.
    err_range: Ptr<FlagError>,
}
struct FlagStop {
    stop: ParseStop,
    usage: Option<UsageCallable>,
    usage_rows: Vec<UsageRow>,
    err_help: Ptr<FlagError>,
    err_parse: Ptr<FlagError>,
}

impl FlagProcess {
    fn initialize(argv: &Slice<Raw>) -> Self {
        // Exact source initialization order for the private roots.
        let err_help = Ptr::new(FlagError { text: b"flag: help requested".to_vec() });
        let err_parse = Ptr::new(FlagError { text: b"parse error".to_vec() });
        let err_range = Ptr::new(FlagError { text: b"value out of range".to_vec() });
        // The source's initialized Usage function value is represented
        // by the late default continuation in FlagStop::write_usage.
        // A checked actual ordinary assignment replaces that slot.
        let command = BoolCommandLine::initialize(argv);
        Self { command, usage:None, err_help, err_parse, err_range }
    }
    fn bool(&mut self, name: Raw, value: bool, usage: Raw) -> Ptr<bool> {
        assert!(name.iter().all(|b| (32..=126).contains(b)) &&
                usage.iter().all(|b| (32..=126).contains(b) || *b == b'\n'));
        self.command.bool(name,value,usage)
    }
    fn string(&mut self, name: Raw, value: Raw, usage: Raw) -> Ptr<Raw> {
        assert!(name.iter().all(|b| (32..=126).contains(b)) &&
                usage.iter().all(|b| (32..=126).contains(b) || *b == b'\n'));
        self.command.string(name,value,usage)
    }
    fn sorted_usage_rows(&self) -> Vec<UsageRow> {
        let mut usage_rows: Vec<UsageRow> = self.command.entries.iter().map(|entry| {
            let default=match &entry.value {
                EntryValue::Bool { default, .. } => UsageDefault::Bool(*default),
                EntryValue::String { default, .. } => UsageDefault::String(default.clone()),
            };
            UsageRow{name:entry.name.clone(),usage:entry.usage.clone(),default}
        }).collect();
        usage_rows.sort_by(|a,b|a.name.cmp(&b.name));
        usage_rows
    }
    fn begin_parse(&mut self, argv: &Slice<Raw>) -> FlagStop {
        let stop = self.command.parse(argv);
        assert!(!self.command.entries.is_empty(),"missing checked flag registrations");
        FlagStop { stop, usage:self.usage.clone(), usage_rows:self.sorted_usage_rows(), err_help: self.err_help.clone(), err_parse: self.err_parse.clone() }
    }
}

// Canonical UnquoteUsage for the two admitted stock Value kinds. The
// first matching backquote pair supplies the printed name; a lone
// backquote leaves raw usage unchanged and falls back to the type name.
fn unquote_usage(row: &UsageRow) -> (Raw, Raw) {
    if let Some(i)=row.usage.iter().position(|&b|b==b'\x60') {
        if let Some(delta)=row.usage[i+1..].iter().position(|&b|b==b'\x60') {
            let j=i+1+delta;
            return (row.usage[i+1..j].to_vec(),[&row.usage[..i],&row.usage[i+1..j],&row.usage[j+1..]].concat());
        }
    }
    let kind=match &row.default { UsageDefault::Bool(_) => Vec::new(), UsageDefault::String(_) => b"string".to_vec() };
    (kind,row.usage.clone())
}

// The canonical sorted PrintDefaults renderer deliberately emits no
// Usage header. Callers snapshot rows before any borrowed state can
// overlap a real callback or inherited writer.
fn write_usage_defaults(rows: &[UsageRow], write: &mut impl FnMut(&[u8])) {
        for entry in rows {
            let (kind,usage)=unquote_usage(entry);
            let mut row=b"  -".to_vec();
            row.extend_from_slice(&entry.name);
            if !kind.is_empty() { row.push(b' '); row.extend_from_slice(&kind); }
            row.extend_from_slice(if row.len()<=4 {b"\t"} else {b"\n    \t"});
            for byte in usage {
                row.push(byte);
                if byte==b'\n' { row.extend_from_slice(b"    \t"); }
            }
            match &entry.default {
                UsageDefault::Bool(true) => row.extend_from_slice(b" (default true)"),
                UsageDefault::Bool(false) => {},
                UsageDefault::String(default) if !default.is_empty() => {
                    let quoted=aggregate_quoted_string(default.as_slice(),Spec{verb:b'q',flags:0,width:None,precision:None})
                        .expect("checked flag raw default quote");
                    row.extend_from_slice(b" (default ");
                    row.extend_from_slice(&quoted);
                    row.push(b')');
                },
                UsageDefault::String(_) => {},
            }
            row.push(b'\n');
            write(&row);
        }

}

impl FlagStop {
    fn message(&self) -> Option<Raw> {
        match &self.stop {
            ParseStop::Done | ParseStop::Help => None,
            ParseStop::BadSyntax(token) => Some([&b"bad flag syntax: "[..], token].concat()),
            ParseStop::Unknown(name) => Some([&b"flag provided but not defined: -"[..], name].concat()),
            ParseStop::MissingValue(name) => Some([&b"flag needs an argument: -"[..], name].concat()),
            ParseStop::InvalidBool { name, raw } => {
                // Reuse the authentic typed Go raw-string quote semantics,
                // not Rust Debug or a second bespoke UTF-8 decoder.
                let q=aggregate_quoted_string(raw.as_slice(),Spec{verb:b'q',flags:0,width:None,precision:None})
                    .expect("checked flag raw scalar quote");
                let reason=self.err_parse.deref_place().load();
                Some([&b"invalid boolean value "[..],&q,&b" for -"[..],name,&b": "[..],&reason.text].concat())
            }
        }
    }
    fn write_usage(&self, argv: &Slice<Raw>, write: &mut impl FnMut(&[u8])) {
        if let Some(actual)=&self.usage {
            // No COMMAND_LINE or pointer storage borrow survives begin_parse.
            // The actual common callable executes normally, so a callback
            // may invoke PrintDefaults or a separately proved stream owner.
            actual.call_or((),crate::go_callable::nil_call);
            return;
        }
        // Canonical global Usage: not the startup-captured command name.
        // Sample at this logical write, after an earlier failf message.
        let name=argv.get(0);
        write(&[&b"Usage of "[..],&name,&b":\n"[..]].concat());
        write_usage_defaults(&self.usage_rows,write);
    }
    fn finish(self, argv: &Slice<Raw>, mut write: impl FnMut(&[u8])) -> Option<i32> {
        // The emission boundary must pass only the owned host writer.
        // No RefCell borrow or pointer storage borrow spans these writes.
        let error=match &self.stop {
            ParseStop::Done => return None,
            ParseStop::Help => {
                self.write_usage(argv,&mut write);
                self.err_help.clone()
            },
            _ => {
                let message=self.message().expect("checked flag failf message");
                // sprintf -> Fprintln, then usage, then fresh errors.New.
                // Preserve each logical write; never coalesce the three.
                let mut line=message.clone();line.push(b'\n');
                write(&line);
                self.write_usage(argv,&mut write);
                Ptr::new(FlagError { text: message })
            },
        };
        // Canonical ExitOnError decision by the actual sealed ErrHelp
        // identity, never the string value or a reconstructed fresh box.
        Some(if error.same(&self.err_help) { 0 } else { 2 })
    }
}

std::thread_local! {
    static COMMAND_LINE: std::cell::RefCell<Option<FlagProcess>> = const { std::cell::RefCell::new(None) };
}

// Called only by the approved stock startup action, exactly once, not
// from Bool or Parse. Caller must supply actual shared os.Args header.
pub(crate) fn initialize_flag_command(argv: &Slice<Raw>) {
    COMMAND_LINE.with(|cell|{
        let mut state=cell.borrow_mut();
        assert!(state.is_none(),"different duplicate flag startup");
        *state=Some(FlagProcess::initialize(argv));
    });
}
pub(crate) fn flag_bool(name: Raw, value: bool, usage: Raw) -> Ptr<bool> {
    COMMAND_LINE.with(|cell|{
        cell.borrow_mut().as_mut().expect("missing checked flag startup").bool(name,value,usage)
    })
}
pub(crate) fn flag_string(name: Raw, value: Raw, usage: Raw) -> Ptr<Raw> {
    COMMAND_LINE.with(|cell|{
        cell.borrow_mut().as_mut().expect("missing checked flag startup").string(name,value,usage)
    })
}
// Return the exact sampled residual slice descriptor; no new argv,
// allocation, host read or private mutable state borrow survives.
pub(crate) fn flag_args() -> Slice<Raw> {
    COMMAND_LINE.with(|cell|{
        cell.borrow().as_ref().expect("missing checked flag startup").command.tail()
    })
}
// These internal operations require the ordinary provider's checked source
// and physical external global Store/Load receipts. They use the existing
// ordinary callable carrier, not a static rewrite of the generated target.
pub(crate) fn flag_usage_store(actual: UsageCallable) {
    assert!(!actual.is_nil(),"missing checked nonnil ordinary Usage callback");
    COMMAND_LINE.with(|cell|{
        cell.borrow_mut().as_mut().expect("missing checked flag startup").usage=Some(actual);
    });
}
pub(crate) fn flag_usage_load() -> UsageCallable {
    COMMAND_LINE.with(|cell|{
        cell.borrow().as_ref().expect("missing checked flag startup").usage.clone().expect("missing dominating ordinary Usage assignment")
    })
}
// This internal continuation has no source/provider admission by itself.
pub(crate) fn flag_print_defaults(mut write: impl FnMut(&[u8])) {
    let rows=COMMAND_LINE.with(|cell|{
        cell.borrow().as_ref().expect("missing checked flag startup").sorted_usage_rows()
    });
    write_usage_defaults(&rows,&mut write);
}
// Returns only an internal requested process exit; the exact checked
// caller must route it through the independently owned existing process
// exit boundary. This function does not write or exit on its own.
pub(crate) fn flag_parse(argv: &Slice<Raw>, write: impl FnMut(&[u8])) -> Option<i32> {
    let stop=COMMAND_LINE.with(|cell|{
        cell.borrow_mut().as_mut().expect("missing checked flag startup").begin_parse(argv)
    });
    stop.finish(argv,write)
}

#[cfg(test)]
mod failure_tests {
    use super::*;
    #[test]
    fn exact_distinct_sentinel_late_usage_and_write_order() {
        let before=Slice::literal(vec![b"before".to_vec(),b"unused".to_vec()]);
        let mut process=FlagProcess::initialize(&before);
        assert!(!process.err_help.same(&process.err_parse));
        assert!(!process.err_help.same(&process.err_range));
        assert!(!process.err_parse.same(&process.err_range));
        assert_eq!(process.err_range.deref_place().load().text.as_slice(),b"value out of range");
        let slot=process.bool(b"q".to_vec(),true,b"toggle".to_vec());
        before.set(0,b"after".to_vec());before.set(1,b"-q=wrong".to_vec());
        let mut writes=Vec::<Raw>::new();
        let stop=process.begin_parse(&before);
        assert!(!slot.deref_place().load());
        assert_eq!(stop.finish(&before,|row|writes.push(row.to_vec())),Some(2));
        assert_eq!(writes,vec![b"invalid boolean value \"wrong\" for -q: parse error\n".to_vec(),
            b"Usage of after:\n".to_vec(),b"  -q\ttoggle (default true)\n".to_vec()]);
        assert_eq!(process.command.initial_name().as_slice(),b"before");
    }
    #[test]
    fn exact_help_unknown_bad_syntax_and_raw_quote() {
        let rows: &[(&[u8],Option<i32>,&[&[u8]])]=&[
            (b"-h",Some(0),&[b"Usage of now:\n",b"  -long\n    \tdetail\n"]),
            (b"-other",Some(2),&[b"flag provided but not defined: -other\n",b"Usage of now:\n",b"  -long\n    \tdetail\n"]),
            (b"---long",Some(2),&[b"bad flag syntax: ---long\n",b"Usage of now:\n",b"  -long\n    \tdetail\n"]),
            (b"-long=\xff\n",Some(2),&[b"invalid boolean value \"\\xff\\n\" for -long: parse error\n",b"Usage of now:\n",b"  -long\n    \tdetail\n"]),
            (b"-long",None,&[]),
        ];
        for (input,status,want) in rows {
            let args=Slice::literal(vec![b"before".to_vec(),input.to_vec()]);
            let mut proc=FlagProcess::initialize(&args);
            let _=proc.bool(b"long".to_vec(),false,b"detail".to_vec());
            args.set(0,b"now".to_vec());
            let mut writes=Vec::<Raw>::new();
            assert_eq!(&proc.begin_parse(&args).finish(&args,|row|writes.push(row.to_vec())),status);
            assert_eq!(writes,want.iter().map(|r|r.to_vec()).collect::<Vec<_>>());
        }
    }
}

#[cfg(test)]
mod generic_command_tests {
    use super::*;
    fn argv(parts: &[&[u8]]) -> Slice<Raw> {
        Slice::literal(parts.iter().map(|s|s.to_vec()).collect())
    }
    #[test]
    fn string_bool_distinct_slots_and_actual_residual_alias() {
        let a=argv(&[b"app",b"-g",b"-dash",b"-r",b"--",b"tail"]);
        let mut cmd=BoolCommandLine::initialize(&a);
        let reverse=cmd.bool(b"r".to_vec(),false,b"reverse".to_vec());
        let greeting=cmd.string(b"g".to_vec(),b"Hello".to_vec(),b"Greet with `greeting`".to_vec());
        assert_eq!(cmd.parse(&a),ParseStop::Done);
        assert!(reverse.deref_place().load());
        assert_eq!(greeting.deref_place().load(),b"-dash".to_vec());
        let rest=cmd.tail();
        assert_eq!(rest.to_vec(),vec![b"tail".to_vec()]);
        rest.set(0,b"new".to_vec());
        assert_eq!(a.get(5),b"new".to_vec());
        assert_eq!(cmd.tail().get(0),b"new".to_vec());
    }
    #[test]
    fn multiple_flags_inline_repeat_and_missing_string_value() {
        let rows: &[(&[&[u8]],&[u8],bool,&[&[u8]],ParseStop)]=&[
            (&[b"app"],b"Hello",false,&[],ParseStop::Done),
            (&[b"app",b"--g=one",b"-r=TRUE",b"-g=",b"-r=false",b"rest",b"-g=ignored"],b"",false,&[b"rest",b"-g=ignored"],ParseStop::Done),
            (&[b"app",b"-g"],b"Hello",false,&[],ParseStop::MissingValue(b"g".to_vec())),
            (&[b"app",b"-g",b"-r"],b"-r",false,&[],ParseStop::Done),
            (&[b"app",b"-r",b"-g=two",b"-r=wrong"],b"two",false,&[],ParseStop::InvalidBool{name:b"r".to_vec(),raw:b"wrong".to_vec()}),
        ];
        for (parts,word,flag,tail,stop) in rows {
            let a=argv(parts);let mut cmd=BoolCommandLine::initialize(&a);
            let r=cmd.bool(b"r".to_vec(),false,b"reverse".to_vec());
            let g=cmd.string(b"g".to_vec(),b"Hello".to_vec(),b"greeting".to_vec());
            assert_eq!(&cmd.parse(&a),stop);
            assert_eq!(r.deref_place().load(),*flag);
            assert_eq!(g.deref_place().load(),word.to_vec());
            assert_eq!(cmd.tail().to_vec(),tail.iter().map(|s|s.to_vec()).collect::<Vec<_>>());
        }
    }
    std::thread_local! {
        static USAGE_WRITES: std::cell::RefCell<Vec<Raw>> = const { std::cell::RefCell::new(Vec::new()) };
    }
    fn usage_write(row: &[u8]) {
        USAGE_WRITES.with(|cell|cell.borrow_mut().push(row.to_vec()));
    }
    fn actual_custom_usage(_: ()) {
        usage_write(b"callback\n");
        flag_print_defaults(usage_write);
    }
    #[test]
    fn custom_usage_uses_same_callable_slot_outside_flag_state_borrow() {
        let a=argv(&[b"app",b"-unknown"]);
        initialize_flag_command(&a);
        let _=flag_bool(b"v".to_vec(),false,b"verbose".to_vec());
        let target=UsageCallable::direct(actual_custom_usage);
        flag_usage_store(target);
        flag_usage_load().call_or((),crate::go_callable::nil_call);
        usage_write(b"continued\n");
        assert_eq!(USAGE_WRITES.with(|cell|cell.take()),vec![b"callback\n".to_vec(),b"  -v\tverbose\n".to_vec(),b"continued\n".to_vec()]);
        assert_eq!(flag_parse(&a,usage_write),Some(2));
        assert_eq!(USAGE_WRITES.with(|cell|cell.take()),vec![b"flag provided but not defined: -unknown\n".to_vec(),b"callback\n".to_vec(),b"  -v\tverbose\n".to_vec()]);
        COMMAND_LINE.with(|cell|{let _=cell.take();});
    }
    #[test]
    fn actual_sorted_print_defaults_rows_have_no_header() {
        let a=argv(&[b"flag-usage-neutral"]);
        let mut proc=FlagProcess::initialize(&a);
        let _=proc.string(b"name".to_vec(),b"world".to_vec(),b"greet `name`".to_vec());
        let _=proc.bool(b"v".to_vec(),false,b"verbose output".to_vec());
        let _=proc.bool(b"usage".to_vec(),false,b"show usage and return".to_vec());
        let mut rows=Vec::<Raw>::new();
        write_usage_defaults(&proc.sorted_usage_rows(),&mut |row|rows.push(row.to_vec()));
        assert_eq!(rows,vec![b"  -name name\n    \tgreet name (default \"world\")\n".to_vec(),
            b"  -usage\n    \tshow usage and return\n".to_vec(),b"  -v\tverbose output\n".to_vec()]);
    }
    #[test]
    fn exact_sorted_default_usage_and_string_missing_effect() {
        let a=argv(&[b"app",b"-g"]);
        let mut proc=FlagProcess::initialize(&a);
        let _=proc.bool(b"r".to_vec(),true,b"reverse".to_vec());
        let _=proc.string(b"g".to_vec(),b"Hello".to_vec(),b"Greet with `greeting`".to_vec());
        let mut rows=Vec::<Raw>::new();
        assert_eq!(proc.begin_parse(&a).finish(&a,|row|rows.push(row.to_vec())),Some(2));
        assert_eq!(rows,vec![b"flag needs an argument: -g\n".to_vec(),b"Usage of app:\n".to_vec(),
            b"  -g greeting\n    \tGreet with greeting (default \"Hello\")\n".to_vec(),
            b"  -r\treverse (default true)\n".to_vec()]);
    }
}
