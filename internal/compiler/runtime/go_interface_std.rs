//! Typed standard-library interface adapters for the generic backend.
//! This module depends only on the shared interface and memory runtime,
//! not on an application, source fixture or host Go implementation.

use std::rc::Rc;
use crate::go_interface::{BoxBuilder, EqualityFault, FormatFault, InterfaceValue, MethodKey, TypeInfo, TypeKey};
use crate::go_memory::Slice;

// The actual errors.New result has private concrete Go type
// *errors.errorString. No source package outside errors can name this
// type, so its provider reserves one TypeKey outside generated IR IDs.
// Each constructor is a fresh pointer; an interface copy retains it.
const ERROR_STRING: TypeInfo = TypeInfo {
    key: TypeKey::NATIVE_ERROR_STRING,
    name: "*errors.errorString",
    comparable: true,
};
pub fn new_text_error(message: Vec<u8>, error_method: MethodKey) -> InterfaceValue {
    BoxBuilder::new(ERROR_STRING, Rc::new(message), &[error_method])
        .method(error_method, |message: &Rc<Vec<u8>>, ()| message.as_ref().clone())
        .comparable(|a,b| Ok::<bool,EqualityFault>(Rc::ptr_eq(a,b)))
        .key_validator(|_| Ok::<(),EqualityFault>(()))
        .finish()
}

// Canonical errors.Join keeps a fresh pointer owner and a separate
// packed slice of the actual nonnil interface values. The slice's
// backing storage remains shared with Unwrap() []error. Error calls
// each child lazily, including duplicate and nested children.
const JOIN_ERROR: TypeInfo = TypeInfo {
    key: TypeKey::NATIVE_JOIN_ERROR,
    name: "*errors.joinError",
    comparable: true,
};
struct JoinedError {
    causes: Slice<InterfaceValue>,
    error_method: MethodKey,
}

// Last-owner destruction of a private Join may release another Join
// through its ordinary shared []error backing. Queue only those actual
// slice descriptors, and drop each outside the queue borrow. Reentrant
// Join destruction appends work instead of growing the Rust call stack.
// An independently retained Unwrap slice remains an ordinary alias:
// dropping the descriptor neither clears nor mutates its backing.
struct JoinDropQueue {
    draining: bool,
    pending: Vec<Slice<InterfaceValue>>,
}
// A queue with a thread-local destructor could already be inaccessible
// when a later thread-local owner releases its Join. Keep only the empty
// reusable state itself non-destructing. Every actual queued descriptor
// and the queue allocation are still released at the end of each drain.
type JoinDropCell=std::cell::RefCell<std::mem::ManuallyDrop<JoinDropQueue>>;
std::thread_local! {
    static JOIN_DROP_QUEUE: JoinDropCell =
        const { std::cell::RefCell::new(std::mem::ManuallyDrop::new(JoinDropQueue { draining:false, pending:Vec::new() })) };
}
struct JoinDropDrain<'a> {
    queue:&'a JoinDropCell,
    complete:bool,
}
impl JoinDropDrain<'_> {
    fn drain(&mut self){
        loop{
            // Reentrant Join destruction can enqueue more actual child
            // descriptors. Never hold the borrow across destruction.
            let next=self.queue.borrow_mut().pending.pop();
            match next{
                Some(slice)=>drop(slice),
                None=>break,
            }
        }
        let empty={
            let mut state=self.queue.borrow_mut();
            state.draining=false;
            std::mem::take(&mut state.pending)
        };
        self.complete=true;
        drop(empty);
    }
}
impl Drop for JoinDropDrain<'_> {
    fn drop(&mut self){
        // If a Rust child destructor unwinds, release outstanding work
        // instead of leaving descriptors in non-destructing TLS.
        if !self.complete{self.drain();}
    }
}
impl Drop for JoinedError {
    fn drop(&mut self){
        // This const, non-destructing TLS slot remains available during
        // other thread-local destructors on the qualified Linux runtime.
        JOIN_DROP_QUEUE.with(|queue|{
            {
                let mut state=queue.borrow_mut();
                state.pending.push(std::mem::take(&mut self.causes));
                if state.draining{return;}
                state.draining=true;
            }
            let mut drain=JoinDropDrain{queue,complete:false};
            drain.drain();
        });
    }
}
fn joined_error_message(owner: &Rc<JoinedError>, (): ()) -> Vec<u8> {
    let mut message=Vec::new();
    // One frame per exact native Join. Do not recursively enter the
    // private Join adapter or eagerly materialize its child messages.
    // Each slot remains sampled immediately before its actual visit.
    let mut frames=vec![(owner.causes.clone(),owner.error_method,0i64)];
    while let Some((causes,key,next))=frames.last_mut(){
        if *next==causes.len(){frames.pop();continue;}
        if *next!=0{message.push(b'\n');}
        let cause=causes.get(*next);
        let method=*key;
        *next+=1;
        if let Some(join)=cause.assert_concrete::<Rc<JoinedError>>(TypeKey::NATIVE_JOIN_ERROR){
            frames.push((join.causes.clone(),join.error_method,0));
        }else{
            let child=cause.bind_method::<(),Vec<u8>>(method)
                .expect("Go errors.Join child Error method").call(());
            message.extend(child);
        }
    }
    message
}
pub fn join_errors(errors:Slice<InterfaceValue>,error_method:MethodKey,unwrap_many:MethodKey)->InterfaceValue{
    let mut causes=Vec::new();
    for index in 0..errors.len(){
        let child=errors.get(index);
        if !child.is_nil(){causes.push(child);}
    }
    if causes.is_empty(){return InterfaceValue::nil();}
    let owner=Rc::new(JoinedError{causes:Slice::literal(causes),error_method});
    BoxBuilder::new(JOIN_ERROR,owner,&[error_method,unwrap_many])
        .method(error_method,joined_error_message)
        .method(unwrap_many,|owner:&Rc<JoinedError>,()|owner.causes.clone())
        .comparable(|a,b|Ok::<bool,EqualityFault>(Rc::ptr_eq(a,b)))
        .key_validator(|_|Ok::<(),EqualityFault>(()))
        .finish()
}

#[derive(Clone,Copy)]
pub struct FormatKeys {
    pub error: MethodKey,
    pub stringer: MethodKey,
    pub formatter: MethodKey,
}

// The stock single-%w fmt.Errorf result is the distinct private
// pointer type *fmt.wrapError. Keep its rendered message, its actual
// sampled cause interface, and fresh pointer identity. Copying the
// returned interface shares that owner, while two calls are unequal.
const FMT_WRAP_ERROR: TypeInfo = TypeInfo {
    key: TypeKey::NATIVE_FMT_WRAP_ERROR,
    name: "*fmt.wrapError",
    comparable: true,
};
struct WrappedError {
    message: Vec<u8>,
    cause: InterfaceValue,
}
pub fn formatted_error(
    args: &[InterfaceValue],
    pieces: &[crate::go_fmt_scalar::Piece],
    keys: FormatKeys,
    unwrap_method: MethodKey,
    wrapped: Option<usize>,
) -> Result<InterfaceValue,crate::go_fmt_scalar::ScalarFormatFault> {
    // Preserve the existing actual formatter invocation order. Only
    // after rendering does the stock wrapper retain the sampled cause.
    let message=crate::go_fmt_scalar::render(args,pieces,keys)?;
    let Some(index)=wrapped else {
        return Ok(new_text_error(message,keys.error));
    };
    let cause=args.get(index).ok_or(crate::go_fmt_scalar::ScalarFormatFault::MissingArgument)?.clone();
    // The checked valid single-wrap domain already proves this actual
    // nonnil error interface. A typed nil payload remains a real box.
    if !cause.implements(&[keys.error]){
        return Err(crate::go_fmt_scalar::ScalarFormatFault::Unsupported);
    }
    Ok(BoxBuilder::new(FMT_WRAP_ERROR,Rc::new(WrappedError{message,cause}),&[keys.error,unwrap_method])
        .method(keys.error,|owner:&Rc<WrappedError>,()|owner.message.clone())
        .method(unwrap_method,|owner:&Rc<WrappedError>,()|owner.cause.clone())
        .comparable(|a,b|Ok::<bool,EqualityFault>(Rc::ptr_eq(a,b)))
        .key_validator(|_|Ok::<(),EqualityFault>(()))
        .finish())
}

// errors.Unwrap only checks the actual structural Unwrap() error
// method. No method or true nil interface yields genuine nil. This is
// not errors.Is, multiwrap traversal, or a text-based cause heuristic.
pub fn unwrap_error(error:InterfaceValue,unwrap_method:MethodKey)->InterfaceValue{
    match error.assert_interface(&[unwrap_method]){
        None=>InterfaceValue::nil(),
        Some(actual)=>actual.bind_method::<(),InterfaceValue>(unwrap_method)
            .expect("Go errors.Unwrap method dispatch").call(()),
    }
}

#[derive(Clone,Copy)]
pub struct ErrorIsKeys {
    pub is_method: MethodKey,
    pub unwrap: MethodKey,
    pub unwrap_many: MethodKey,
}

#[derive(Debug)]
pub enum ErrorIsFault {
    Equality(EqualityFault),
    UnprovedMultiUnwrap,
}

// The selected errors.Is single and canonical Join branches: true interface nil,
// actual target comparability, equality before the custom Is method,
// and only then the actual structural Unwrap() error callback.
// Do not compare error strings, fabricate a wrapped cause, snapshot a
// mutable receiver, or detect cycles by returning a made-up false.
// Ordinary equality faults keep the existing checked error boundary;
// no Go panic/recovery or cyclic termination claim is made here.
pub fn is_error(mut error:InterfaceValue,target:InterfaceValue,keys:ErrorIsKeys)->Result<bool,ErrorIsFault>{
    if error.is_nil()||target.is_nil(){
        return Ok(error.is_nil()&&target.is_nil());
    }
    let target_comparable=target.dynamic_type().expect("Go nonnil error interface type").comparable;
    // Retain only the actual shared child slice and next visit index.
    // This preserves depth-first short-circuiting while avoiding Rust
    // recursion for an arbitrarily deep finite canonical Join chain.
    let mut frames:Vec<(Slice<InterfaceValue>,i64)>=Vec::new();
    'visit: loop{
        if !error.is_nil(){
            if target_comparable&&error.go_equal(&target).map_err(ErrorIsFault::Equality)?{
                return Ok(true);
            }
            if let Some(actual)=error.assert_interface(&[keys.is_method]){
                if actual.bind_method::<(InterfaceValue,),bool>(keys.is_method)
                    .expect("Go errors.Is method dispatch").call((target.clone(),)){
                    return Ok(true);
                }
            }
            if let Some(actual)=error.assert_interface(&[keys.unwrap]){
                error=actual.bind_method::<(),InterfaceValue>(keys.unwrap)
                    .expect("Go errors.Is Unwrap dispatch").call(());
                continue 'visit;
            }
            // Only the canonical private native Join owner may expose
            // the multi-unwrap operation in this bounded provider.
            if error.implements(&[keys.unwrap_many]){
                if error.dynamic_type().map(|info|info.key)!=Some(TypeKey::NATIVE_JOIN_ERROR){
                    return Err(ErrorIsFault::UnprovedMultiUnwrap);
                }
                let children=error.bind_method::<(),Slice<InterfaceValue>>(keys.unwrap_many)
                    .expect("Go errors.Join Unwrap method").call(());
                frames.push((children,0));
            }
        }
        // Fetch exactly one actual child immediately before visiting it.
        // A previous child callback can modify later siblings through
        // Unwrap's shared slice; never snapshot the slots into a Vec.
        while let Some((children,next))=frames.last_mut(){
            if *next==children.len(){frames.pop();continue;}
            error=children.get(*next);
            *next+=1;
            continue 'visit;
        }
        return Ok(false);
    }
}

pub fn print_bytes(args: &[InterfaceValue], newline: bool, keys: FormatKeys) -> Result<Vec<u8>,FormatFault> {
    let mut bytes=Vec::new();
    let mut previous_string=false;
    for (index,arg) in args.iter().enumerate() {
        let string_kind=arg.is_string_kind();
        if index>0&&(newline||(!previous_string&&!string_kind)){bytes.push(b' ');}
        bytes.extend(arg.fmt_text(keys.error,keys.stringer,keys.formatter,b'v')?.into_bytes());
        previous_string=string_kind;
    }
    if newline{bytes.push(b'\n');}
    Ok(bytes)
}

// The supported ordinary fmt.Print/Println route discards the returned
// count/error in the Go program. I/O is real and writes the byte payload
// once through the host stream. Return-value/error modelling is a
// separate native adapter, not an invented successful return tuple.
pub fn print_discard(args: &[InterfaceValue], newline:bool, keys: FormatKeys) -> Result<(),FormatFault> {
    use std::io::Write;
    let bytes=print_bytes(args,newline,keys)?;
    let mut out=std::io::stdout().lock();
    let _=out.write_all(&bytes);
    let _=out.flush();
    Ok(())
}

// All stock error variables share actual pointer identity only by
// their particular singleton. The key is the canonical Error() method
// ID of this generated program. Never compare sentinel text.
#[derive(Clone,Copy)]
pub enum IoError {
    Eof, UnexpectedEof, ShortWrite, ShortBuffer, InvalidWrite,
}
impl IoError {
    fn index(self)->usize{
        match self{Self::Eof=>0,Self::UnexpectedEof=>1,Self::ShortWrite=>2,Self::ShortBuffer=>3,Self::InvalidWrite=>4}
    }
    fn message(self)->&'static [u8]{
        match self{
            Self::Eof=>b"EOF",
            Self::UnexpectedEof=>b"unexpected EOF",
            Self::ShortWrite=>b"short write",
            Self::ShortBuffer=>b"short buffer",
            Self::InvalidWrite=>b"invalid write result",
        }
    }
}
thread_local! {
    // The current generic execution agent is single-threaded. A future
    // shared goroutine runtime must move these actual singleton owners
    // to its process-wide shared store before admitting native io there.
    static IO_ERRORS: std::cell::RefCell<[Option<InterfaceValue>;5]> =
        std::cell::RefCell::new(std::array::from_fn(|_| None));
}
pub fn io_error(which:IoError,error_method:MethodKey)->InterfaceValue{
    IO_ERRORS.with(|errors|{
        let mut errors=errors.borrow_mut();
        errors[which.index()].get_or_insert_with(||new_text_error(which.message().to_vec(),error_method)).clone()
    })
}

// Canonical strconv variables in the compile-time proved default-state,
// read-only subset. Both actual errors.New owners are created together
// in their original declaration order, range then syntax. The lazy
// allocation has no distinguishable observation in this sequential,
// no-address/no-mutation profile.
#[derive(Clone,Copy)]
pub enum StrconvError { Range, Syntax }
thread_local! {
    static STRCONV_ERRORS: std::cell::RefCell<Option<[InterfaceValue;2]>> =
        std::cell::RefCell::new(None);
}
pub fn strconv_error(which:StrconvError,error_method:MethodKey)->InterfaceValue{
    STRCONV_ERRORS.with(|errors|{
        let mut errors=errors.borrow_mut();
        let pair=errors.get_or_insert_with(||[
            new_text_error(b"value out of range".to_vec(),error_method),
            new_text_error(b"invalid syntax".to_vec(),error_method),
        ]);
        pair[match which{StrconvError::Range=>0,StrconvError::Syntax=>1}].clone()
    })
}

#[derive(Clone,Copy)]
pub struct IoKeys {
    pub error: MethodKey,
    pub read: MethodKey,
    pub write: MethodKey,
    pub write_to: MethodKey,
    pub read_from: MethodKey,
}
fn equal_error(a:&InterfaceValue,b:&InterfaceValue)->bool {
    a.go_equal(b).expect("Go runtime error-interface comparison")
}
fn read(reader:&InterfaceValue,bytes:Slice<u8>,keys:IoKeys)->(i64,InterfaceValue){
    reader.bind_method::<(Slice<u8>,),(i64,InterfaceValue)>(keys.read)
        .expect("Go io.Reader method dispatch").call((bytes,))
}
fn write(writer:&InterfaceValue,bytes:Slice<u8>,keys:IoKeys)->(i64,InterfaceValue){
    writer.bind_method::<(Slice<u8>,),(i64,InterfaceValue)>(keys.write)
        .expect("Go io.Writer method dispatch").call((bytes,))
}

// Actual Go method-set priority: WriterTo on src first, ReaderFrom on
// dst second, then the shared mutable buffer. The generic native
// adapters invoke the user's emitted methods with the exact same
// interface/pointer/slice values; none of these are hardwired to a stock
// concrete Reader, Writer, source or test.
pub fn copy(dst:InterfaceValue,src:InterfaceValue,keys:IoKeys)->(i64,InterfaceValue){
    if src.implements(&[keys.write_to]){
        return src.bind_method::<(InterfaceValue,),(i64,InterfaceValue)>(keys.write_to)
            .expect("Go io.WriterTo method dispatch").call((dst,));
    }
    if dst.implements(&[keys.read_from]){
        return dst.bind_method::<(InterfaceValue,),(i64,InterfaceValue)>(keys.read_from)
            .expect("Go io.ReaderFrom method dispatch").call((src,));
    }
    let buf=Slice::<u8>::make(32768,32768);
    let eof=io_error(IoError::Eof,keys.error);
    let mut written=0i64;
    loop{
        let (nr,er)=read(&src,buf.clone(),keys);
        if nr>0{
            let (mut nw,mut ew)=write(&dst,buf.view(None,Some(nr),None),keys);
            if nw<0||nr<nw{
                nw=0;
                if ew.is_nil(){ew=io_error(IoError::InvalidWrite,keys.error);}
            }
            written=written.wrapping_add(nw);
            if !ew.is_nil(){return (written,ew);}
            if nr!=nw{return (written,io_error(IoError::ShortWrite,keys.error));}
        }
        if !er.is_nil(){
            return (written,if equal_error(&er,&eof){InterfaceValue::nil()}else{er});
        }
    }
}

// Go io.WriteString dispatches the actual dynamic StringWriter before
// the ordinary mutable []byte(s) fallback. Neither branch acquires an
// external writer: the compiler demanded the exact generated methods.
pub fn write_string(writer:InterfaceValue,s:Vec<u8>,write:MethodKey,write_string:MethodKey)->(i64,InterfaceValue){
    if writer.implements(&[write_string]){
        return writer.bind_method::<(Vec<u8>,),(i64,InterfaceValue)>(write_string)
            .expect("Go io.StringWriter method dispatch").call((s,));
    }
    writer.bind_method::<(Slice<u8>,),(i64,InterfaceValue)>(write)
        .expect("Go io.Writer method dispatch").call((Slice::literal(s),))
}

pub fn read_at_least(reader:InterfaceValue,buf:Slice<u8>,min:i64,keys:IoKeys)->(i64,InterfaceValue){
    if buf.len()<min{return (0,io_error(IoError::ShortBuffer,keys.error));}
    let mut n=0i64;
    let mut err=InterfaceValue::nil();
    while n<min&&err.is_nil(){
        let (nn,next_err)=read(&reader,buf.view(Some(n),None,None),keys);
        n=n.wrapping_add(nn);
        err=next_err;
    }
    if n>=min{err=InterfaceValue::nil();}
    else if n>0&&equal_error(&err,&io_error(IoError::Eof,keys.error)){
        err=io_error(IoError::UnexpectedEof,keys.error);
    }
    (n,err)
}
pub fn read_full(reader:InterfaceValue,buf:Slice<u8>,keys:IoKeys)->(i64,InterfaceValue){
    let min=buf.len();
    read_at_least(reader,buf,min,keys)
}

#[cfg(test)]
mod tests{
    use super::*;
    #[test]
    fn native_join_last_owner_deep_reclamation_preserves_shared_unwrap(){
        let error=MethodKey(1);
        let unwrap_many=MethodKey(2);
        let keys=ErrorIsKeys {is_method:MethodKey(3),unwrap:MethodKey(4),unwrap_many};
        let leaf=new_text_error(b"leaf".to_vec(),error);
        let mut root=leaf.clone();
        let mut owners=Vec::new();
        for _ in 0..16384{
            root=join_errors(Slice::literal(vec![root]),error,unwrap_many);
            let owner=root.assert_concrete::<Rc<JoinedError>>(TypeKey::NATIVE_JOIN_ERROR).unwrap();
            owners.push(Rc::downgrade(&owner));
        }
        assert_eq!(root.bind_method::<(),Vec<u8>>(error).unwrap().call(()),b"leaf".to_vec());
        assert!(is_error(root.clone(),leaf.clone(),keys).unwrap());
        // Only Weak probes remain outside this actual singleton chain.
        // Complete last-owner release must destroy every native payload.
        drop(root);
        assert!(owners.iter().all(|owner|owner.upgrade().is_none()));
        JOIN_DROP_QUEUE.with(|queue| {
            let state=queue.borrow();
            assert!(!state.draining&&state.pending.is_empty());
        });

        let replacement=new_text_error(b"replacement".to_vec(),error);
        let joined=join_errors(Slice::literal(vec![leaf.clone()]),error,unwrap_many);
        let owner=joined.assert_concrete::<Rc<JoinedError>>(TypeKey::NATIVE_JOIN_ERROR).unwrap();
        let probe=Rc::downgrade(&owner);
        drop(owner);
        let alias=joined.bind_method::<(),Slice<InterfaceValue>>(unwrap_many).unwrap().call(());
        drop(joined);
        assert!(probe.upgrade().is_none());
        assert_eq!((alias.len(),alias.cap()),(1,1));
        assert_eq!(alias.get(0).go_equal(&leaf),Ok(true));
        alias.set(0,replacement.clone());
        assert_eq!(alias.get(0).go_equal(&replacement),Ok(true));
        drop(alias);
        JOIN_DROP_QUEUE.with(|queue| {
            let state=queue.borrow();
            assert!(!state.draining&&state.pending.is_empty());
        });
    }

    #[test]
    fn native_join_late_thread_local_last_owner_reclamation(){
        // Initialize a destructible TLS owner before first touching the
        // native queue. Its destructor is later than a destructing queue
        // would be. The Rc objects are created and destroyed entirely
        // within this Rust test thread; no Go concurrency is claimed.
        struct OnExit {
            root:Option<InterfaceValue>,
            probes:Vec<std::rc::Weak<JoinedError>>,
            alias_parent:Option<InterfaceValue>,
            alias:Slice<InterfaceValue>,
            alias_owner:std::rc::Weak<JoinedError>,
            alias_leaf:InterfaceValue,
            result:std::sync::mpsc::Sender<(usize,bool,bool,bool)>,
        }
        impl Drop for OnExit {
            fn drop(&mut self){
                drop(self.root.take());
                let reclaimed=self.probes.iter().filter(|w|w.upgrade().is_none()).count();
                drop(self.alias_parent.take());
                let replacement=new_text_error(b"late replacement".to_vec(),MethodKey(1));
                let alias_live=self.alias_owner.upgrade().is_none()&&(self.alias.len(),self.alias.cap())==(1,1)
                    &&self.alias.get(0).go_equal(&self.alias_leaf)==Ok(true);
                self.alias.set(0,replacement.clone());
                let alias_live=alias_live&&self.alias.get(0).go_equal(&replacement)==Ok(true);
                let empty=JOIN_DROP_QUEUE.with(|queue| {
                    let state=queue.borrow();
                    !state.draining&&state.pending.is_empty()&&state.pending.capacity()==0
                });
                let available=JOIN_DROP_QUEUE.try_with(|_|()).is_ok();
                self.result.send((reclaimed,empty,available,alias_live)).unwrap();
            }
        }
        std::thread_local!{
            static EXIT_OWNER:std::cell::RefCell<Option<OnExit>>=const{std::cell::RefCell::new(None)};
        }
        let (send,recv)=std::sync::mpsc::channel();
        std::thread::Builder::new().stack_size(512*1024).spawn(move||{
            EXIT_OWNER.with(|x|assert!(x.borrow().is_none()));
            JOIN_DROP_QUEUE.with(|queue|{
                let state=queue.borrow();
                assert!(!state.draining&&state.pending.is_empty());
            });
            let error=MethodKey(1);
            let unwrap_many=MethodKey(2);
            let mut root=new_text_error(b"tls leaf".to_vec(),error);
            let mut probes=Vec::new();
            for _ in 0..16384{
                root=join_errors(Slice::literal(vec![root]),error,unwrap_many);
                let owner=root.assert_concrete::<Rc<JoinedError>>(TypeKey::NATIVE_JOIN_ERROR).unwrap();
                probes.push(Rc::downgrade(&owner));
            }
            let alias_leaf=new_text_error(b"late alias".to_vec(),error);
            let alias_parent=join_errors(Slice::literal(vec![alias_leaf.clone()]),error,unwrap_many);
            let owner=alias_parent.assert_concrete::<Rc<JoinedError>>(TypeKey::NATIVE_JOIN_ERROR).unwrap();
            let alias_owner=Rc::downgrade(&owner);
            drop(owner);
            let alias=alias_parent.bind_method::<(),Slice<InterfaceValue>>(unwrap_many).unwrap().call(());
            EXIT_OWNER.with(|x|*x.borrow_mut()=Some(OnExit{root:Some(root),probes,alias_parent:Some(alias_parent),
                alias,alias_owner,alias_leaf,result:send}));
        }).unwrap().join().unwrap();
        assert_eq!(recv.recv_timeout(std::time::Duration::from_secs(2)).unwrap(),(16384,true,true,true));
    }

    #[test]
    fn native_join_recurring_late_alias_release_smoke(){
        // The recurring current-runtime smoke uses a different, smaller
        // two-child chain retained by the outer Unwrap descriptor until
        // the late TLS owner drops it. The full separate 16K control is
        // not invoked by this smoke.
        struct LateAlias {
            root:Option<InterfaceValue>,
            alias:Option<Slice<InterfaceValue>>,
            probes:Vec<std::rc::Weak<JoinedError>>,
            marker:InterfaceValue,
            result:std::sync::mpsc::Sender<(bool,bool,bool)>,
        }
        impl Drop for LateAlias {
            fn drop(&mut self){
                drop(self.root.take());
                let retained=self.probes.last().unwrap().upgrade().is_none()
                    &&self.probes[..self.probes.len()-1].iter().all(|w|w.upgrade().is_some());
                let alias=self.alias.take().unwrap();
                let live=(alias.len(),alias.cap())==(2,2)
                    &&alias.get(0).assert_concrete::<Rc<JoinedError>>(TypeKey::NATIVE_JOIN_ERROR).is_some()
                    &&alias.get(1).go_equal(&self.marker)==Ok(true);
                let replacement=new_text_error(b"current TLS replacement".to_vec(),MethodKey(1));
                alias.set(1,replacement.clone());
                let live=live&&alias.get(1).go_equal(&replacement)==Ok(true);
                drop(alias);
                let released=self.probes.iter().all(|w|w.upgrade().is_none());
                let empty=JOIN_DROP_QUEUE.with(|queue|{
                    let state=queue.borrow();
                    !state.draining&&state.pending.is_empty()&&state.pending.capacity()==0
                });
                self.result.send((retained,live,released&&empty)).unwrap();
            }
        }
        std::thread_local!{
            static LATE_ALIAS:std::cell::RefCell<Option<LateAlias>>=const{std::cell::RefCell::new(None)};
        }
        let (send,recv)=std::sync::mpsc::channel();
        std::thread::Builder::new().stack_size(256*1024).spawn(move||{
            LATE_ALIAS.with(|slot|assert!(slot.borrow().is_none()));
            JOIN_DROP_QUEUE.with(|queue|{
                let state=queue.borrow();
                assert!(!state.draining&&state.pending.is_empty());
            });
            let error=MethodKey(1);
            let unwrap_many=MethodKey(2);
            let marker=new_text_error(b"current TLS marker".to_vec(),error);
            let mut root=marker.clone();
            let mut probes=Vec::new();
            for _ in 0..2048{
                root=join_errors(Slice::literal(vec![root,marker.clone()]),error,unwrap_many);
                let owner=root.assert_concrete::<Rc<JoinedError>>(TypeKey::NATIVE_JOIN_ERROR).unwrap();
                probes.push(Rc::downgrade(&owner));
            }
            let alias=root.bind_method::<(),Slice<InterfaceValue>>(unwrap_many).unwrap().call(());
            LATE_ALIAS.with(|slot|*slot.borrow_mut()=Some(LateAlias{root:Some(root),alias:Some(alias),
                probes,marker,result:send}));
        }).unwrap().join().unwrap();
        assert_eq!(recv.recv_timeout(std::time::Duration::from_secs(2)).unwrap(),(true,true,true));
    }

    #[test]
    fn stock_error_new_identity_and_sentinel(){
        let error=MethodKey(1);
        let a=new_text_error(b"EOF".to_vec(),error);
        let b=new_text_error(b"EOF".to_vec(),error);
        let eof=io_error(IoError::Eof,error);
        assert_eq!(a.go_equal(&b),Ok(false));
        assert_eq!(a.go_equal(&a.clone()),Ok(true));
        assert_eq!(a.go_equal(&eof),Ok(false));
        assert_eq!(eof.go_equal(&io_error(IoError::Eof,error)),Ok(true));
        assert_eq!(eof.bind_method::<(),Vec<u8>>(error).unwrap().call(()),b"EOF".to_vec());
    }
}
