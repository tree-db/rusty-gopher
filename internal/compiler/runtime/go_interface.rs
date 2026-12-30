//! Shared typed Go interface transport for the typed-IR backend.
//! There is one nullable dynamic carrier, independent of any Go package
//! or fixture. Dynamic Go type keys and method keys are assigned by the
//! checked compiler, not inferred from Rust representation TypeId.

use std::any::Any;
use std::collections::{BTreeMap, BTreeSet};
use std::rc::Rc;

#[derive(Copy, Clone, Debug, PartialEq, Eq, PartialOrd, Ord, Hash)]
pub struct TypeKey(pub u32);

impl TypeKey {
    // These keys represent real pinned private stock dynamic identities.
    // They are not Rust TypeId and cannot be assigned to translated Go
    // types. Declaring a key never authorizes construction of its payload.
    pub const NATIVE_ERROR_STRING: Self = Self(u32::MAX);
    pub const NATIVE_JOIN_ERROR: Self = Self(u32::MAX - 1);
    pub const NATIVE_RAND_SOURCE: Self = Self(u32::MAX - 2);
    pub const NATIVE_FMT_WRAP_ERROR: Self = Self(u32::MAX - 3);
}

#[derive(Copy, Clone, Debug, PartialEq, Eq, PartialOrd, Ord, Hash)]
pub struct MethodKey(pub u32);

#[derive(Copy, Clone, Debug)]
pub struct TypeInfo {
    pub key: TypeKey,
    // Canonical Go spelling for reflection/panic/formatter consumers.
    pub name: &'static str,
    // Static concrete Go comparability. Comparable aggregates containing
    // an interface still invoke its dynamic comparison at runtime.
    pub comparable: bool,
}

pub struct Method<A, R> {
    body: Rc<dyn Fn(A) -> R>,
}
impl<A, R> Clone for Method<A, R> {
    fn clone(&self) -> Self {
        Self { body: self.body.clone() }
    }
}
impl<A, R> Method<A, R> {
    // The typed IR evaluates/moves operands in source order before this
    // call. A carries the one canonical argument tuple, R the one result
    // or result tuple assigned by the compiler.
    pub fn call(&self, arguments: A) -> R {
        (self.body)(arguments)
    }
}

type Equal = Rc<dyn Fn(&dyn Any) -> Result<bool,EqualityFault>>;
type ValidateKey = Rc<dyn Fn() -> Result<(), EqualityFault>>;
type DefaultFormat = Rc<dyn Fn() -> Vec<u8>>;
type ScalarView = Rc<dyn Fn() -> ScalarAtom>;
type AggregateView = Rc<dyn Fn(crate::go_fmt_scalar::Spec) -> Result<Vec<u8>,crate::go_fmt_scalar::ScalarFormatFault>>;

// Primitive typed data is an optional reusable dynamic observation,
// independent of Go nominal identity and the actual user method set.
// A recovery adapter exists only for a compiler-sealed fmt method.
// The catcher invokes the sampled method exactly once and returns raw Go
// panic payload bytes; it must rethrow every foreign unwind.
pub type FmtCatcher = fn(&dyn Fn() -> Vec<u8>) -> Result<Vec<u8>,Vec<u8>>;
pub enum FmtText { Normal(Vec<u8>), Diagnostic(Vec<u8>) }
impl FmtText {
    pub fn into_bytes(self) -> Vec<u8> { match self { Self::Normal(b)|Self::Diagnostic(b)=>b } }
}

pub enum ScalarAtom {
    Bool(bool), Signed(i64), Unsigned(u64), Text(Vec<u8>),
    Float32(f32), Float64(f64),
    Complex64(f32,f32), Complex128(f64,f64),
}

struct DynamicValue {
    info: TypeInfo,
    // Value boxing owns a concrete source value copy. Pointer, slice and
    // map clones are header/reference copies from the shared Go runtime,
    // so boxing those never copies their pointees/backing.
    payload: Rc<dyn Any>,
    // The actual FULL language method set is distinct from native
    // callable coverage, so interface assertions never incorrectly
    // fail just because an unused native adapter was not generated.
    declared: BTreeSet<MethodKey>,
    methods: BTreeMap<MethodKey, Rc<dyn Any>>,
    fmt_catchers: BTreeMap<MethodKey, (FmtCatcher, Option<Rc<dyn Fn() -> bool>>)>,
    equal: Option<Equal>,
    validate_key: Option<ValidateKey>,
    string_kind: bool,
    default_format: Option<DefaultFormat>,
    scalar_view: Option<ScalarView>,
    aggregate_view: Option<AggregateView>,
}

#[derive(Clone, Default)]
pub struct InterfaceValue(Option<Rc<DynamicValue>>);

#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub enum BindFault {
    NilInterface,
    NoSuchMethod,
    UnimplementedAdapter,
    AdapterSignatureMismatch,
}

#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub enum EqualityFault {
    Uncomparable(&'static str),
}

#[derive(Copy, Clone, Debug, PartialEq, Eq)]
pub enum FormatFault {
    Binding(BindFault),
    UnsupportedFormatter(&'static str),
    Unavailable(&'static str),
}

impl InterfaceValue {
    pub fn nil() -> Self {
        Self(None)
    }
    pub fn is_nil(&self) -> bool {
        self.0.is_none()
    }
    pub fn dynamic_type(&self) -> Option<TypeInfo> {
        self.0.as_ref().map(|value| value.info)
    }

    // Static interface assignment (upcast) is checked by go/types before
    // emission. It retains exactly this dynamic value, even when the
    // static target interface type is different.
    pub fn rebox_interface(&self) -> Self {
        self.clone()
    }

    // The nil interface is never a successful type assertion, including
    // to the empty interface. Missing methods are a distinct language
    // fact from an unimplemented native call adapter.
    pub fn implements(&self, required: &[MethodKey]) -> bool {
        self.0.as_ref().is_some_and(|value| {
            required.iter().all(|key| value.declared.contains(key))
        })
    }
    pub fn assert_interface(&self, required: &[MethodKey]) -> Option<Self> {
        if self.implements(required) {
            Some(self.clone())
        } else {
            None
        }
    }

    // Concrete nominal assertion. Some(concrete typed nil) is a genuine
    // successful assertion, not a failed assertion or nil interface.
    // A type key may describe a different named Go type even where two
    // concrete values share precisely the same Rust representation.
    pub fn assert_concrete<T: Clone + 'static>(&self, key: TypeKey) -> Option<T> {
        let value = self.0.as_ref()?;
        if value.info.key != key {
            return None;
        }
        let payload = value.payload.downcast_ref::<T>()
            .expect("typed IR dynamic Go type key/representation mismatch");
        Some(payload.clone())
    }

    // Binding a method value captures the already evaluated receiver.
    // A later rebinding of the source interface does not change this
    // callable. Actual pointer receiver effects remain on the same
    // pointee; generated value receiver adapters copy at invocation.
    pub fn bind_method<A: 'static, R: 'static>(&self, key: MethodKey) -> Result<Method<A, R>, BindFault> {
        let value = self.0.as_ref().ok_or(BindFault::NilInterface)?;
        if !value.declared.contains(&key) {
            return Err(BindFault::NoSuchMethod);
        }
        let method = value.methods.get(&key).ok_or(BindFault::UnimplementedAdapter)?;
        method.downcast_ref::<Method<A, R>>().cloned()
            .ok_or(BindFault::AdapterSignatureMismatch)
    }

    pub fn scalar_atom(&self)->Option<ScalarAtom>{
        self.0.as_ref()?.scalar_view.as_ref().map(|view|view())
    }
    pub fn aggregate_render(&self,spec:crate::go_fmt_scalar::Spec)->Option<Result<Vec<u8>,crate::go_fmt_scalar::ScalarFormatFault>>{
        if !spec.ordinary_aggregate()&&!spec.go_syntax()&&!spec.byte_text()&&!spec.byte_decimal()&&!spec.bare_pointer_address(){return None;}
        self.0.as_ref()?.aggregate_view.as_ref().map(|view|view(spec))
    }
    pub fn is_string_kind(&self) -> bool {
        self.0.as_ref().is_some_and(|v| v.string_kind)
    }

    // The exact generic fmt provider asks for these canonical method
    // identities. Formatting traits have real Go method precedence;
    // unknown custom Formatter/aggregate behavior must not silently
    // use a host representation or skip the actual user method.
    pub fn default_text(
        &self, error: MethodKey, stringer: MethodKey, formatter: MethodKey,
    ) -> Result<Vec<u8>, FormatFault> {
        let Some(value) = &self.0 else { return Ok(b"<nil>".to_vec()); };
        if value.declared.contains(&formatter) {
            return Err(FormatFault::UnsupportedFormatter(value.info.name));
        }
        if value.declared.contains(&error) {
            return self.bind_method::<(),Vec<u8>>(error)
                .map(|method| method.call(())).map_err(FormatFault::Binding);
        }
        if value.declared.contains(&stringer) {
            return self.bind_method::<(),Vec<u8>>(stringer)
                .map(|method| method.call(())).map_err(FormatFault::Binding);
        }
        match &value.default_format {
            Some(render) => Ok(render()),
            None => match &value.aggregate_view{
                Some(render)=>render(crate::go_fmt_scalar::Spec::default_value())
                    .map_err(|_|FormatFault::Unavailable(value.info.name)),
                None=>Err(FormatFault::Unavailable(value.info.name)),
            },
        }
    }

    // Only implicit fmt uses this entry. The ordinary default_text
    // contract is unchanged; other consumers must never swallow a Go
    // panic merely because a method is also used by fmt.
    pub fn fmt_text(&self,error:MethodKey,stringer:MethodKey,formatter:MethodKey,verb:u8)
        -> Result<FmtText,FormatFault> {
        let Some(value)=&self.0 else { return Ok(FmtText::Normal(b"<nil>".to_vec())); };
        if value.declared.contains(&formatter) {
            return Err(FormatFault::UnsupportedFormatter(value.info.name));
        }
        let selected=if value.declared.contains(&error){Some((error,b"Error".as_slice()))}
            else if value.declared.contains(&stringer){Some((stringer,b"String".as_slice()))}
            else{None};
        if let Some((key,name))=selected {
            if let Some((catch, nil_receiver))=value.fmt_catchers.get(&key) {
                let method=self.bind_method::<(),Vec<u8>>(key).map_err(FormatFault::Binding)?;
                return Ok(match catch(&||method.call(())) {
                    Ok(text)=>FmtText::Normal(text),
                    Err(payload)=>{
                        // Go calls the actual method before treating its panic
                        // on a dynamically typed nil pointer specially. A
                        // nil-aware method returning normally is still formatted.
                        if nil_receiver.as_ref().is_some_and(|is_nil| is_nil()) {
                            return Ok(FmtText::Diagnostic(b"<nil>".to_vec()));
                        }
                        let mut text=b"%!".to_vec();
                        text.push(verb);
                        text.extend_from_slice(b"(PANIC=");
                        text.extend_from_slice(name);
                        text.extend_from_slice(b" method: ");
                        text.extend_from_slice(&payload);
                        text.push(b')');
                        FmtText::Diagnostic(text)
                    }
                });
            }
        }
        self.default_text(error,stringer,formatter).map(FmtText::Normal)
    }

    // A map key is checked even when a map has no matching keys (or even
    // no entries). Recursively inspect every interface field rather than
    // comparing a value with itself, which could short-circuit at NaN.
    pub fn map_key_validate(&self) -> Result<(), EqualityFault> {
        match &self.0 {
            None => Ok(()),
            Some(value) => match &value.validate_key {
                Some(check) => check(),
                None => Err(EqualityFault::Uncomparable(value.info.name)),
            },
        }
    }

    // Keep the language-correct comparable/error decision separate from
    // the generic Go panic/stack runtime, to be owned by the caller.
    // Do NOT shortcut when the two dynamic boxes are the same Rc: for
    // example the same boxed NaN is still not equal to itself.
    pub fn go_equal(&self, other: &Self) -> Result<bool, EqualityFault> {
        match (&self.0, &other.0) {
            (None, None) => Ok(true),
            (None, Some(_)) | (Some(_), None) => Ok(false),
            (Some(left), Some(right)) => {
                if left.info.key != right.info.key {
                    return Ok(false);
                }
                match &left.equal {
                    Some(equal) => equal(right.payload.as_ref()),
                    None => Err(EqualityFault::Uncomparable(left.info.name)),
                }
            }
        }
    }
}

// A compiler-generated box adapter registers the actual language method
// set of a concrete Go type. T must implement the shared runtime's Go
// value-copy semantics (represented by Clone on emitted ordinary types).
pub struct BoxBuilder<T: Clone + 'static> {
    info: TypeInfo,
    payload: Rc<T>,
    declared: BTreeSet<MethodKey>,
    methods: BTreeMap<MethodKey, Rc<dyn Any>>,
    fmt_catchers: BTreeMap<MethodKey, (FmtCatcher, Option<Rc<dyn Fn() -> bool>>)>,
    equal: Option<Equal>,
    validate_key: Option<ValidateKey>,
    string_kind: bool,
    default_format: Option<DefaultFormat>,
    scalar_view: Option<ScalarView>,
    aggregate_view: Option<AggregateView>,
}

impl<T: Clone + 'static> BoxBuilder<T> {
    pub fn new(info: TypeInfo, value: T, declared: &[MethodKey]) -> Self {
        assert_ne!(info.key.0, 0, "invalid typed IR dynamic type");
        let set: BTreeSet<_> = declared.iter().copied().collect();
        assert_eq!(set.len(), declared.len(), "duplicate typed IR method key");
        assert!(set.iter().all(|key| key.0 != 0), "invalid typed IR method key");
        Self {
            info,
            payload: Rc::new(value),
            declared: set,
            methods: BTreeMap::new(),
            fmt_catchers: BTreeMap::new(),
            equal: None,
            validate_key: None,
            string_kind: false,
            default_format: None,
            scalar_view: None,
            aggregate_view: None,
        }
    }

    // The generated typed adapter is the method's checked concrete
    // selection, including embedded-field traversal and receiver
    // conversion. It is not a host reflect call or an unchecked cast.
    pub fn method<A: 'static, R: 'static>(
        mut self, key: MethodKey, invoke: fn(&T, A) -> R,
    ) -> Self {
        assert!(self.declared.contains(&key), "adapter outside declared Go method set");
        let payload = self.payload.clone();
        let method = Method {
            body: Rc::new(move |arguments: A| invoke(payload.as_ref(), arguments)),
        };
        let old = self.methods.insert(key, Rc::new(method));
        assert!(old.is_none(), "duplicate typed IR method adapter");
        self
    }

    pub fn fmt_catcher(mut self, key: MethodKey, catch: FmtCatcher) -> Self {
        assert!(self.methods.contains_key(&key), "fmt recovery outside bound Go method adapter");
        assert!(self.fmt_catchers.insert(key,(catch,None)).is_none(), "duplicate checked fmt catcher");
        self
    }

    pub fn fmt_pointer_catcher(mut self, key: MethodKey, catch: FmtCatcher, is_nil: fn(&T)->bool) -> Self {
        assert!(self.methods.contains_key(&key), "fmt pointer recovery outside bound Go method adapter");
        let payload=self.payload.clone();
        let predicate: Rc<dyn Fn() -> bool> = Rc::new(move || is_nil(payload.as_ref()));
        assert!(self.fmt_catchers.insert(key,(catch,Some(predicate))).is_none(), "duplicate checked fmt pointer catcher");
        self
    }

    pub fn comparable(mut self, equal: fn(&T, &T) -> Result<bool, EqualityFault>) -> Self {
        assert!(self.info.comparable, "comparison for statically uncomparable Go type");
        assert!(self.equal.is_none(), "duplicate typed IR comparability adapter");
        let payload = self.payload.clone();
        self.equal = Some(Rc::new(move |other: &dyn Any| {
            let right = other.downcast_ref::<T>()
                .expect("typed IR Go equality representation mismatch");
            equal(payload.as_ref(), right)
        }));
        self
    }

    pub fn key_validator(mut self, validate: fn(&T) -> Result<(), EqualityFault>) -> Self {
        assert!(self.info.comparable, "map-key validator for statically uncomparable Go type");
        assert!(self.validate_key.is_none(), "duplicate typed IR map-key validator");
        let payload = self.payload.clone();
        self.validate_key = Some(Rc::new(move || validate(payload.as_ref())));
        self
    }

    // A typed default formatter is a reusable concrete type adapter.
    // It does not inspect source or guess Go's representation via Debug.
    pub fn default_format(mut self, string_kind: bool, render: fn(&T) -> Vec<u8>) -> Self {
        assert!(self.default_format.is_none(), "duplicate typed IR default-format adapter");
        self.string_kind = string_kind;
        let payload = self.payload.clone();
        self.default_format = Some(Rc::new(move || render(payload.as_ref())));
        self
    }

    pub fn scalar_atom(mut self,view:fn(&T)->ScalarAtom)->Self{
        assert!(self.scalar_view.is_none(),"duplicate typed scalar observation");
        let payload=self.payload.clone();
        self.scalar_view=Some(Rc::new(move ||view(payload.as_ref())));
        self
    }

    pub fn aggregate_format(mut self,render:fn(&T,crate::go_fmt_scalar::Spec)->Result<Vec<u8>,crate::go_fmt_scalar::ScalarFormatFault>)->Self{
        assert!(self.aggregate_view.is_none(),"duplicate typed aggregate observation");
        let payload=self.payload.clone();
        self.aggregate_view=Some(Rc::new(move |spec|render(payload.as_ref(),spec)));
        self
    }

    pub fn finish(self) -> InterfaceValue {
        assert_eq!(
            self.info.comparable, self.equal.is_some(),
            "typed IR concrete comparable type lost its comparator",
        );
        assert_eq!(self.info.comparable, self.validate_key.is_some(),
            "typed IR concrete comparable type lost its map-key validator");
        let payload: Rc<dyn Any> = self.payload;
        InterfaceValue(Some(Rc::new(DynamicValue {
            info: self.info,
            payload,
            declared: self.declared,
            methods: self.methods,
            fmt_catchers: self.fmt_catchers,
            equal: self.equal,
            validate_key: self.validate_key,
            string_kind: self.string_kind,
            default_format: self.default_format,
            scalar_view: self.scalar_view,
            aggregate_view: self.aggregate_view,
        })))
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::cell::Cell;

    const VALUE: MethodKey = MethodKey(1);
    const ADD: MethodKey = MethodKey(2);
    const EXTRA: MethodKey = MethodKey(3);
    const INT: TypeInfo = TypeInfo { key: TypeKey(1), name: "p.Number", comparable: true };
    const OTHER_INT: TypeInfo = TypeInfo { key: TypeKey(2), name: "q.Number", comparable: true };
    const POINTER: TypeInfo = TypeInfo { key: TypeKey(3), name: "*p.Counter", comparable: true };
    const FLOAT: TypeInfo = TypeInfo { key: TypeKey(4), name: "float64", comparable: true };
    const SLICE: TypeInfo = TypeInfo { key: TypeKey(5), name: "[]int", comparable: false };

    fn ordinary_key<T>(_: &T) -> Result<(), EqualityFault> { Ok(()) }
    fn get_i32(value: &i32, (): ()) -> i32 { *value }
    fn add_i32(value: &i32, args: (i32,i32)) -> i32 { *value + args.0 + args.1 }
    fn same_i32(a:&i32,b:&i32)->Result<bool,EqualityFault> { Ok(a==b) }
    type Counter = Option<Rc<Cell<i32>>>;
    fn get_ptr(value: &Counter, (): ()) -> i32 {
        value.as_ref().map_or(-1, |v| v.get())
    }
    fn add_ptr(value: &Counter, delta:i32) -> i32 {
        let v = value.as_ref().expect("non-nil counter");
        v.set(v.get()+delta);
        v.get()
    }
    fn same_ptr(a:&Counter,b:&Counter)->Result<bool,EqualityFault> {
        Ok(match (a,b) {
            (None,None)=>true,
            (Some(a),Some(b))=>Rc::ptr_eq(a,b),
            _=>false,
        })
    }
    fn same_float(a:&f64,b:&f64)->Result<bool,EqualityFault> { Ok(a==b) }

    #[test]
    fn actual_type_identity_and_value_snapshot() {
        let mut local = 8i32;
        let first = BoxBuilder::new(INT,local,&[VALUE,ADD])
            .method(VALUE,get_i32).method(ADD,add_i32).comparable(same_i32).key_validator(ordinary_key).finish();
        local = 30;
        let second = BoxBuilder::new(OTHER_INT,local,&[VALUE])
            .method(VALUE,get_i32).comparable(same_i32).key_validator(ordinary_key).finish();
        assert_eq!(first.dynamic_type().unwrap().name,"p.Number");
        assert_eq!(first.assert_concrete::<i32>(INT.key),Some(8));
        assert_eq!(first.assert_concrete::<i32>(OTHER_INT.key),None);
        assert_eq!(first.bind_method::<(),i32>(VALUE).unwrap().call(()),8);
        assert_eq!(first.bind_method::<(i32,i32),i32>(ADD).unwrap().call((2,3)),13);
        assert_eq!(first.go_equal(&second),Ok(false));
        assert!(first.assert_interface(&[VALUE]).is_some());
        assert!(first.assert_interface(&[VALUE,EXTRA]).is_none());
    }

    #[test]
    fn typed_nil_and_method_value_receiver_identity() {
        let absent = InterfaceValue::nil();
        let boxed_nil = BoxBuilder::new(POINTER,None::<Rc<Cell<i32>>>,&[VALUE,ADD])
            .method(VALUE,get_ptr).method(ADD,add_ptr).comparable(same_ptr).key_validator(ordinary_key).finish();
        assert!(absent.is_nil());
        assert!(!boxed_nil.is_nil());
        assert!(boxed_nil.assert_concrete::<Counter>(POINTER.key).is_some_and(|p| p.is_none()));
        assert!(absent.assert_interface(&[]).is_none());
        assert!(boxed_nil.assert_interface(&[]).is_some());
        assert_eq!(boxed_nil.bind_method::<(),i32>(VALUE).unwrap().call(()),-1);
        assert_eq!(boxed_nil.go_equal(&absent),Ok(false));

        let actual = Rc::new(Cell::new(1));
        let mut interface = BoxBuilder::new(POINTER,Some(actual.clone()),&[VALUE,ADD])
            .method(VALUE,get_ptr).method(ADD,add_ptr).comparable(same_ptr).key_validator(ordinary_key).finish();
        let upcast = interface.rebox_interface();
        let retained = interface.bind_method::<i32,i32>(ADD).unwrap();
        interface = boxed_nil;
        assert_eq!(retained.call(7),8);
        assert_eq!(actual.get(),8);
        assert_eq!(upcast.bind_method::<(),i32>(VALUE).unwrap().call(()),8);
        assert_eq!(interface.bind_method::<(),i32>(VALUE).unwrap().call(()),-1);
    }

    #[test]
    fn typed_default_format_method_precedence() {
        let stringer = MethodKey(20);
        let error = MethodKey(21);
        let formatter = MethodKey(22);
        let plain = BoxBuilder::new(INT, 7i32, &[])
            .comparable(same_i32).key_validator(ordinary_key)
            .default_format(false, |v| v.to_string().into_bytes()).finish();
        assert_eq!(plain.default_text(error,stringer,formatter), Ok(b"7".to_vec()));
        let special = BoxBuilder::new(INT, 7i32, &[error,stringer])
            .method(error, |_: &i32, ()| b"error".to_vec())
            .method(stringer, |_: &i32, ()| b"stringer".to_vec())
            .comparable(same_i32).key_validator(ordinary_key)
            .default_format(false, |v| v.to_string().into_bytes()).finish();
        assert_eq!(special.default_text(error,stringer,formatter), Ok(b"error".to_vec()));
        assert_eq!(InterfaceValue::nil().default_text(error,stringer,formatter), Ok(b"<nil>".to_vec()));
        let custom = BoxBuilder::new(INT, 7i32, &[formatter])
            .comparable(same_i32).key_validator(ordinary_key).finish();
        assert_eq!(custom.default_text(error,stringer,formatter), Err(FormatFault::UnsupportedFormatter("p.Number")));
    }

    #[test]
    fn comparison_and_declared_method_facts() {
        let nan = BoxBuilder::new(FLOAT,f64::NAN,&[]).comparable(same_float).key_validator(ordinary_key).finish();
        assert_eq!(nan.go_equal(&nan.clone()),Ok(false));
        let slice = BoxBuilder::new(SLICE,vec![1i32,2],&[]).finish();
        assert_eq!(slice.go_equal(&slice.clone()),Err(EqualityFault::Uncomparable("[]int")));
        assert_eq!(slice.go_equal(&nan),Ok(false));
        assert_eq!(slice.map_key_validate(), Err(EqualityFault::Uncomparable("[]int")));
        assert_eq!(nan.map_key_validate(), Ok(()));
        assert_eq!(InterfaceValue::nil().map_key_validate(), Ok(()));
        // Structural equality may short circuit on NaN, but map-key
        // validation must still detect an uncomparable dynamic field.
        type Record = (f64, InterfaceValue);
        let record = BoxBuilder::new(TypeInfo { key: TypeKey(6), name: "struct", comparable: true },
            (f64::NAN, slice.clone()), &[])
            .comparable(|a:&Record,b:&Record| {
                if a.0 != b.0 { return Ok(false); }
                a.1.go_equal(&b.1)
            })
            .key_validator(|v:&Record| v.1.map_key_validate())
            .finish();
        assert_eq!(record.go_equal(&record), Ok(false));
        assert_eq!(record.map_key_validate(), Err(EqualityFault::Uncomparable("[]int")));
        let partial = BoxBuilder::new(INT,4i32,&[VALUE,EXTRA])
            .method(VALUE,get_i32).comparable(same_i32).key_validator(ordinary_key).finish();
        assert!(partial.implements(&[EXTRA]));
        assert!(matches!(partial.bind_method::<(),i32>(EXTRA),Err(BindFault::UnimplementedAdapter)));
        assert!(matches!(partial.bind_method::<(),i64>(VALUE),Err(BindFault::AdapterSignatureMismatch)));
        assert!(matches!(partial.bind_method::<(),i32>(ADD),Err(BindFault::NoSuchMethod)));
    }
}
