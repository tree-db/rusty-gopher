// Bounded synchronized Go pointer/place runtime prototype.
//
// This is separate from the ordinary Rc/RefCell Go memory runtime.
// No compiler profile selects it yet. Only proven generated structural
// Go values (and synchronized Go programs, not races) are in scope.
// A shared location is real Arc-owned storage, never a pointer snapshot.
// No unsafe Send/Sync, pointer arithmetic, slice window, interface
// carrier, or Go GC/cyclic reclamation claim.

#![allow(dead_code)]

use std::sync::{Arc, Mutex, MutexGuard};

#[derive(Clone, Debug, Eq, Hash, PartialEq)]
enum Step {
    Field(u32),
    Index(usize),
}

#[derive(Clone)]
struct Identity {
    root: Arc<()>,
    path: Vec<Step>,
}
impl Identity {
    fn root() -> Self {
        Self { root: Arc::new(()), path: Vec::new() }
    }
    fn child(&self, step: Step) -> Self {
        let mut child = self.clone();
        child.path.push(step);
        child
    }
    fn same(&self, other: &Self) -> bool {
        Arc::ptr_eq(&self.root, &other.root) && self.path == other.path
    }
}

// Only compiler-owned structural copies may run while the shared root
// is locked. The future typed profile must not implement this sealed
// contract for arbitrary Go callbacks, opaque or non-Send Rust values.
pub(crate) mod structural {
    pub trait Sealed {}
}
pub trait SharedValue: structural::Sealed + Send + 'static {
    fn go_copy(&self) -> Self;
}
macro_rules! scalar {
    ($($t:ty),* $(,)?) => {$(
        impl structural::Sealed for $t {}
        impl SharedValue for $t {
            fn go_copy(&self) -> Self { *self }
        }
    )*};
}
scalar!(bool, i8, i16, i32, i64, isize, u8, u16, u32, u64, usize, f32, f64);
impl<T: SharedValue, const N: usize> structural::Sealed for [T; N] {}
impl<T: SharedValue, const N: usize> SharedValue for [T; N] {
    fn go_copy(&self) -> Self {
        std::array::from_fn(|i| self[i].go_copy())
    }
}

// Synchronous private scoped visitation. Projection functions are
// compiler-generated field/array accesses, not Go code or user
// callbacks. Exposed loads/stores never return a borrowed reference.
trait Location<T: Send + 'static>: Send + Sync {
    fn read(&self, f: &mut dyn FnMut(&T));
    fn write(&self, f: &mut dyn FnMut(&mut T));
}

struct Root<T>(Mutex<T>);
impl<T> Root<T> {
    fn lock(&self) -> MutexGuard<'_, T> {
        // There is no arbitrary user code inside this lock. A caught
        // structural access fault may poison it; recover the actual
        // storage rather than inventing a new value. No broad Go
        // panic/recover equivalence is implied by this policy.
        self.0.lock().unwrap_or_else(|poisoned| poisoned.into_inner())
    }
}
impl<T: Send + 'static> Location<T> for Root<T> {
    fn read(&self, f: &mut dyn FnMut(&T)) {
        f(&self.lock());
    }
    fn write(&self, f: &mut dyn FnMut(&mut T)) {
        f(&mut self.lock());
    }
}

struct Invalid(&'static str);
impl<T: Send + 'static> Location<T> for Invalid {
    fn read(&self, _: &mut dyn FnMut(&T)) { panic!("{}", self.0); }
    fn write(&self, _: &mut dyn FnMut(&mut T)) { panic!("{}", self.0); }
}

trait Projection<S, T>: Send + Sync {
    fn get<'a>(&self, owner: &'a S) -> &'a T;
    fn get_mut<'a>(&self, owner: &'a mut S) -> &'a mut T;
}
struct Field<S, T> {
    read: fn(&S) -> &T,
    write: fn(&mut S) -> &mut T,
}
impl<S, T> Projection<S, T> for Field<S,T> {
    fn get<'a>(&self, owner: &'a S) -> &'a T { (self.read)(owner) }
    fn get_mut<'a>(&self, owner: &'a mut S) -> &'a mut T { (self.write)(owner) }
}
struct Element<S,T> {
    index: usize,
    read: fn(&S,usize) -> &T,
    write: fn(&mut S,usize) -> &mut T,
}
impl<S,T> Projection<S,T> for Element<S,T> {
    fn get<'a>(&self, owner: &'a S) -> &'a T { (self.read)(owner,self.index) }
    fn get_mut<'a>(&self, owner: &'a mut S) -> &'a mut T { (self.write)(owner,self.index) }
}

struct Projected<S: Send + 'static, P> {
    owner: SharedPlace<S>,
    projection: P,
}
impl<S: Send + 'static,T: Send + 'static,P: Projection<S,T>> Location<T> for Projected<S,P> {
    fn read(&self, f: &mut dyn FnMut(&T)) {
        self.owner.location.read(&mut |owner| f(self.projection.get(owner)));
    }
    fn write(&self, f: &mut dyn FnMut(&mut T)) {
        self.owner.location.write(&mut |owner| f(self.projection.get_mut(owner)));
    }
}

/// Real addressable shared storage; cloning copies a location handle.
pub struct SharedPlace<T: Send + 'static> {
    location: Arc<dyn Location<T>>,
    identity: Identity,
}
impl<T: Send + 'static> Clone for SharedPlace<T> {
    fn clone(&self) -> Self {
        Self { location: self.location.clone(), identity: self.identity.clone() }
    }
}
impl<T: Send + 'static> SharedPlace<T> {
    pub fn new(value: T) -> Self {
        Self { location: Arc::new(Root(Mutex::new(value))), identity: Identity::root() }
    }
    pub(crate) fn invalid(message: &'static str) -> Self {
        Self { location: Arc::new(Invalid(message)), identity: Identity::root() }
    }
    pub(crate) fn validate(&self) { self.location.read(&mut |_| {}); }
    pub fn store(&self, value: T) {
        let mut incoming = Some(value);
        let mut displaced = None;
        self.location.write(&mut |slot| {
            displaced = Some(std::mem::replace(slot, incoming.take().expect("shared write visited twice")));
        });
        // A displaced Go handle may destroy an Arc or a Rust test
        // value with Drop. It must never run while a root is locked.
        drop(displaced);
    }
    pub fn address(&self) -> SharedPtr<T> {
        assert!(std::mem::size_of::<T>()>0,"zero-sized pointee outside shared prototype");
        self.validate();
        SharedPtr(Some(self.clone()))
    }
    /// Generated field number and pure projection functions are from
    /// the same checked concrete record layout. No runtime callback.
    pub fn field<U: Send + 'static>(&self, field: u32, read: fn(&T)->&U, write: fn(&mut T)->&mut U) -> SharedPlace<U> {
        SharedPlace {
            location: Arc::new(Projected { owner: self.clone(), projection: Field { read, write } }),
            identity: self.identity.child(Step::Field(field)),
        }
    }
    pub(crate) fn element<U: Send + 'static>(&self, index: usize, read: fn(&T,usize)->&U, write: fn(&mut T,usize)->&mut U) -> SharedPlace<U> {
        SharedPlace {
            location: Arc::new(Projected { owner: self.clone(), projection: Element { index, read, write } }),
            identity: self.identity.child(Step::Index(index)),
        }
    }
    fn diagnostic_address(&self) -> usize {
        let mut address = None;
        self.location.read(&mut |value| { address=Some(std::ptr::from_ref(value) as usize); });
        address.expect("shared physical place did not provide address")
    }
}
impl<T: SharedValue> SharedPlace<T> {
    pub fn load(&self) -> T {
        let mut out = None;
        self.location.read(&mut |value| { out=Some(value.go_copy()); });
        out.expect("shared read did not visit its value")
    }
}
impl<T: Send+'static,const N:usize> SharedPlace<[T;N]> {
    pub fn index_place(&self, index: i64) -> SharedPlace<T> {
        match usize::try_from(index) {
            Ok(i) if i<N => self.element(i, |a,i| &a[i], |a,i| &mut a[i]),
            _ => SharedPlace::invalid("Go array index out of range"),
        }
    }
}

/// The fixed-capacity shared slice provider is deliberately restricted
/// to actual built-in Rust primitive element representations. Its backing
/// never contains a reference, a callback, or a retained SharedPtr.
pub trait SharedSliceScalar: SharedValue + Copy + Default {}
macro_rules! slice_scalar {
    ($($t:ty),* $(,)?) => {$(impl SharedSliceScalar for $t {})*};
}
slice_scalar!(bool,i8,i16,i32,i64,u8,u16,u32,u64,f32,f64);

/// A Go value-copy of this header preserves the one actual synchronized
/// backing; a view only adjusts header bounds. No growth or array alias
/// provider is admitted by the compiler's separate scalar slice profile.
pub struct SharedSlice<T: SharedSliceScalar> {
    backing: Option<SharedPlace<Vec<T>>>,
    offset: usize,
    len: usize,
    cap: usize,
}
impl<T: SharedSliceScalar> Clone for SharedSlice<T> {
    fn clone(&self)->Self {
        Self { backing:self.backing.clone(),offset:self.offset,len:self.len,cap:self.cap }
    }
}
impl<T: SharedSliceScalar> Default for SharedSlice<T> {
    fn default()->Self {
        Self { backing:None,offset:0,len:0,cap:0 }
    }
}
impl<T: SharedSliceScalar> structural::Sealed for SharedSlice<T> {}
impl<T: SharedSliceScalar> SharedValue for SharedSlice<T> {
    fn go_copy(&self)->Self { self.clone() }
}
impl<T: SharedSliceScalar> SharedSlice<T> {
    pub fn make(len:i64,cap:i64)->Self {
        let len=usize::try_from(len).expect("Go slice length out of range");
        let cap=usize::try_from(cap).expect("Go slice capacity out of range");
        assert!(len<=cap,"Go slice length exceeds capacity");
        // Every accessible capacity slot is initialized, not merely
        // Vec's reserved allocation. This backing never reallocates.
        let mut items=Vec::with_capacity(cap);
        items.resize(cap,T::default());
        Self { backing:Some(SharedPlace::new(items)),offset:0,len,cap }
    }
    pub fn is_nil(&self)->bool { self.backing.is_none() }
    pub fn len(&self)->i64 { i64::try_from(self.len).expect("Go slice length out of range") }
    pub fn cap(&self)->i64 { i64::try_from(self.cap).expect("Go slice capacity out of range") }
    pub fn index_place(&self,index:i64)->SharedPlace<T> {
        let Ok(index)=usize::try_from(index) else { return SharedPlace::invalid("Go slice index out of range"); };
        if index>=self.len { return SharedPlace::invalid("Go slice index out of range"); }
        let at=self.offset.checked_add(index).expect("Go slice backing index overflow");
        let backing=self.backing.as_ref().expect("nonnull Go slice element lacks backing");
        backing.element(at,|source,i|&source[i],|source,i|&mut source[i])
    }
    pub fn get(&self,index:i64)->T { self.index_place(index).load() }
    pub fn set(&self,index:i64,value:T) { self.index_place(index).store(value); }
    pub fn view(&self,low:Option<i64>,high:Option<i64>,max:Option<i64>)->Self {
        let low=usize::try_from(low.unwrap_or(0)).expect("Go slice low bound out of range");
        let high=usize::try_from(high.unwrap_or_else(||self.len())).expect("Go slice high bound out of range");
        let max=usize::try_from(max.unwrap_or_else(||self.cap())).expect("Go slice max bound out of range");
        assert!(low<=high&&high<=max&&max<=self.cap,"Go slice bounds out of range");
        let offset=self.offset.checked_add(low).expect("Go slice backing offset overflow");
        Self { backing:self.backing.clone(),offset,len:high-low,cap:max-low }
    }
}

/// Nullable shared Go pointer. Cloning transfers identity, never
/// pointee contents. Nonnil zero-sized pointees are outside this
/// prototype and rejected at construction (ordinary zero-sized values
/// and a nil pointer remain valid). Nil faults are deferred to access.
pub struct SharedPtr<T: Send+'static>(Option<SharedPlace<T>>);
impl<T: Send+'static> Clone for SharedPtr<T> {
    fn clone(&self) -> Self { Self(self.0.clone()) }
}
impl<T: Send+'static> Default for SharedPtr<T> {
    fn default() -> Self { Self(None) }
}
impl<T: Send+'static> SharedPtr<T> {
    pub fn new(value:T)->Self {
        assert!(std::mem::size_of::<T>()>0,"zero-sized pointee outside shared prototype");
        Self(Some(SharedPlace::new(value)))
    }
    pub fn is_nil(&self)->bool { self.0.is_none() }
    pub fn deref_place(&self)->SharedPlace<T> {
        self.0.clone().unwrap_or_else(||SharedPlace::invalid("nil Go pointer"))
    }
    pub fn same(&self, other:&Self)->bool {
        match (&self.0,&other.0) {
            (None,None)=>true,
            (Some(a),Some(b))=>{
                assert!(std::mem::size_of::<T>()>0,"zero-sized pointer identity outside shared prototype");
                a.identity.same(&b.identity)
            },
            _=>false,
        }
    }
    pub fn diagnostic_address_bytes(&self)->Vec<u8> {
        let address=match &self.0 {
            None=>0,
            Some(place)=>{
                assert!(std::mem::size_of::<T>()>0,"zero-sized pointer diagnostic outside shared prototype");
                place.diagnostic_address()
            }
        };
        format!("0x{address:x}").into_bytes()
    }
}
impl<T:Send+'static> PartialEq for SharedPtr<T> {
    fn eq(&self,other:&Self)->bool { self.same(other) }
}
impl<T:Send+'static> Eq for SharedPtr<T> {}
impl<T:Send+'static> structural::Sealed for SharedPtr<T>{}
impl<T:Send+'static> SharedValue for SharedPtr<T> {
    fn go_copy(&self)->Self { self.clone() }
}
