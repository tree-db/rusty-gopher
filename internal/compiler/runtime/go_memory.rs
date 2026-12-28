// Generic, single-threaded Go value and place representation.
//
// A typed lowering may select this runtime for ordinary representable values.
// Clone is Go value transfer: generated structs/arrays clone each field,
// slice/pointer/function handles clone their identities rather than backing
// contents. No user callback or Go expression executes inside a location
// borrow. Bounds and nil are checked when a captured place is accessed,
// not while its left-hand-side operands are being evaluated.
//
// Rc owns the roots for this first single-threaded path; cyclic heap object
// collection is not claimed. The typed frontend must not enable arbitrary
// cyclic retention, concurrent access, or zero-size pointer comparison until
// their representation/capabilities are established.

#![allow(dead_code)]

use std::cell::RefCell;
use std::rc::Rc;

#[derive(Clone, Debug, Eq, Hash, PartialEq)]
enum Step {
    Field(u32),
    Index(usize),
    // A typed array projected onto a slice backing at this element offset.
    Window(usize, usize),
}

#[derive(Clone)]
struct Identity {
    root: Rc<()>,
    steps: Vec<Step>,
}

impl Identity {
    fn root() -> Self {
        Self {
            root: Rc::new(()),
            steps: Vec::new(),
        }
    }

    fn child(&self, step: Step) -> Self {
        let mut child = self.clone();
        // A window does not invent a new element location. Flatten an index
        // or further array window into the original backing coordinate.
        let merged = match (child.steps.last(), &step) {
            (Some(Step::Window(start, _)), Step::Index(offset)) => {
                Some(Step::Index(start.checked_add(*offset).expect("array window offset overflow")))
            }
            (Some(Step::Window(start, _)), Step::Window(offset, len)) => {
                Some(Step::Window(start.checked_add(*offset).expect("array window offset overflow"), *len))
            }
            _ => None,
        };
        match merged {
            Some(step) => {
                child.steps.pop();
                child.steps.push(step);
            }
            None => child.steps.push(step),
        }
        child
    }

    fn same(&self, other: &Self) -> bool {
        Rc::ptr_eq(&self.root, &other.root) && self.steps == other.steps
    }
}

// Object-safe scoped visitation is internal only. Expose load/store rather
// than Rust references, so Go calls can observe/re-enter aliased places.
trait Location<T> {
    fn read(&self, f: &mut dyn FnMut(&T));
    fn write(&self, f: &mut dyn FnMut(&mut T));
    // Only a physically visited value may provide its own address.
    // A slice-array view can visit a temporary value snapshot instead.
    fn physical_read(&self) -> bool { false }
    fn diagnostic_address(&self) -> usize;
}

struct Root<T>(RefCell<T>);

impl<T> Location<T> for Root<T> {
    fn read(&self, f: &mut dyn FnMut(&T)) {
        f(&self.0.borrow());
    }

    fn write(&self, f: &mut dyn FnMut(&mut T)) {
        f(&mut self.0.borrow_mut());
    }

    fn physical_read(&self) -> bool { true }

    fn diagnostic_address(&self) -> usize {
        self.0.as_ptr() as usize
    }
}

struct Invalid(&'static str);

impl<T> Location<T> for Invalid {
    fn read(&self, _: &mut dyn FnMut(&T)) {
        panic!("{}", self.0);
    }

    fn write(&self, _: &mut dyn FnMut(&mut T)) {
        panic!("{}", self.0);
    }

    fn diagnostic_address(&self) -> usize {
        panic!("{}", self.0)
    }
}

trait Projection<S, T> {
    fn get<'a>(&self, value: &'a S) -> &'a T;
    fn get_mut<'a>(&self, value: &'a mut S) -> &'a mut T;
}

struct Field<S, T> {
    read: fn(&S) -> &T,
    write: fn(&mut S) -> &mut T,
}

impl<S, T> Projection<S, T> for Field<S, T> {
    fn get<'a>(&self, value: &'a S) -> &'a T {
        (self.read)(value)
    }

    fn get_mut<'a>(&self, value: &'a mut S) -> &'a mut T {
        (self.write)(value)
    }
}

struct Element<S, T> {
    index: usize,
    read: fn(&S, usize) -> &T,
    write: fn(&mut S, usize) -> &mut T,
}

impl<S, T> Projection<S, T> for Element<S, T> {
    fn get<'a>(&self, value: &'a S) -> &'a T {
        (self.read)(value, self.index)
    }

    fn get_mut<'a>(&self, value: &'a mut S) -> &'a mut T {
        (self.write)(value, self.index)
    }
}

struct Projected<S: 'static, P> {
    owner: Place<S>,
    projection: P,
}

impl<S: 'static, T: 'static, P: Projection<S, T>> Location<T> for Projected<S, P> {
    fn read(&self, f: &mut dyn FnMut(&T)) {
        self.owner
            .location
            .read(&mut |value| f(self.projection.get(value)));
    }

    fn write(&self, f: &mut dyn FnMut(&mut T)) {
        self.owner
            .location
            .write(&mut |value| f(self.projection.get_mut(value)));
    }

    fn physical_read(&self) -> bool {
        self.owner.location.physical_read()
    }

    fn diagnostic_address(&self) -> usize {
        let mut result = None;
        if self.physical_read() {
            // The visit is a scoped actual reference, including Vec
            // backing elements that are not inside their Vec header.
            // No generated Go expression or user callback runs here.
            self.read(&mut |v| result = Some(std::ptr::from_ref(v) as usize));
            return result.expect("physical Go place did not provide an address");
        }
        // A projection into a copied slice-array window is not itself
        // a real backing address. Its concrete Rust field/element offset
        // is invariant for this typed value, so apply it to the actual
        // parent backing address, never exposing a snapshot address.
        self.owner.location.read(&mut |owner| {
            let base = std::ptr::from_ref(owner) as usize;
            let projected = std::ptr::from_ref(self.projection.get(owner)) as usize;
            let offset = projected.checked_sub(base).expect("Go place projection is outside snapshot");
            assert!(offset.checked_add(std::mem::size_of::<T>())
                .is_some_and(|end| end <= std::mem::size_of::<S>()),
                "Go place projection is outside snapshot");
            result = Some(offset);
        });
        self.owner.location.diagnostic_address()
            .checked_add(result.expect("Go place snapshot did not provide an offset"))
            .expect("Go place diagnostic address overflow")
    }
}

/// Addressable, typed Go storage. Cloning a Place copies its location
/// handle, while loading performs the value transfer of its contents.
pub struct Place<T: 'static> {
    location: Rc<dyn Location<T>>,
    identity: Identity,
}

impl<T: 'static> Clone for Place<T> {
    fn clone(&self) -> Self {
        Self {
            location: self.location.clone(),
            identity: self.identity.clone(),
        }
    }
}

impl<T: 'static> Place<T> {
    pub fn new(value: T) -> Self {
        Self {
            location: Rc::new(Root(RefCell::new(value))),
            identity: Identity::root(),
        }
    }

    fn invalid(message: &'static str) -> Self {
        Self {
            location: Rc::new(Invalid(message)),
            identity: Identity::root(),
        }
    }

    pub fn store(&self, value: T) {
        let mut value = Some(value);
        self.location.write(&mut |slot| {
            *slot = value.take().expect("location write called twice");
        });
    }

    fn validate(&self) {
        self.location.read(&mut |_| {});
    }

    pub fn address(&self) -> Ptr<T> {
        self.validate();
        Ptr(Some(self.clone()))
    }

    /// The field number belongs to the original typed field selection.
    /// Projection functions are generated from its concrete record layout;
    /// they cannot run arbitrary Go code or inspect/mutate other fields.
    pub fn field<U: 'static>(
        &self,
        field: u32,
        read: fn(&T) -> &U,
        write: fn(&mut T) -> &mut U,
    ) -> Place<U> {
        Place {
            location: Rc::new(Projected {
                owner: self.clone(),
                projection: Field { read, write },
            }),
            identity: self.identity.child(Step::Field(field)),
        }
    }

    fn element<U: 'static>(
        &self,
        index: usize,
        read: fn(&T, usize) -> &U,
        write: fn(&mut T, usize) -> &mut U,
    ) -> Place<U> {
        Place {
            location: Rc::new(Projected {
                owner: self.clone(),
                projection: Element { index, read, write },
            }),
            identity: self.identity.child(Step::Index(index)),
        }
    }
}

impl<T: Clone + 'static> Place<T> {
    pub fn load(&self) -> T {
        let mut result = None;
        self.location.read(&mut |value| {
            result = Some(value.clone());
        });
        result.expect("location read did not produce a value")
    }
}

/// Nil or a stable Go place, not a Rust borrow. Pointer equality uses
/// the root and typed projection path, not the identity of a new adapter.
pub struct Ptr<T: 'static>(Option<Place<T>>);

impl<T: 'static> Clone for Ptr<T> {
    fn clone(&self) -> Self {
        Self(self.0.clone())
    }
}

impl<T: 'static> Default for Ptr<T> {
    fn default() -> Self {
        Self(None)
    }
}

impl<T: 'static> Ptr<T> {
    pub fn new(value: T) -> Self {
        Self(Some(Place::new(value)))
    }

    pub fn is_nil(&self) -> bool {
        self.0.is_none()
    }

    /// Built-in print/println is implementation-specific. Report a real
    /// address of this Rust representation (never an invented Go address)
    /// using the pinned Go command's ordinary lowercase hexadecimal syntax.
    /// The compiler admits only concrete nonzero-size typed Go pointees.
    pub fn diagnostic_address_bytes(&self) -> Vec<u8> {
        let address = match &self.0 {
            None => 0,
            Some(place) => {
                assert!(std::mem::size_of::<T>() > 0, "zero-size Rust pointer diagnostic unsupported");
                place.location.diagnostic_address()
            }
        };
        format!("0x{address:x}").into_bytes()
    }

    pub fn deref_place(&self) -> Place<T> {
        self.0
            .clone()
            .unwrap_or_else(|| Place::invalid("nil Go pointer"))
    }

    pub fn same(&self, other: &Self) -> bool {
        match (&self.0, &other.0) {
            (None, None) => true,
            (Some(a), Some(b)) => a.identity.same(&b.identity),
            _ => false,
        }
    }
}

// A generated recursive nominal pointer shell queues only its actual
// owned header. Non-destructing TLS is kept empty between drains, so
// release remains available during later thread-local destructors.
// No user callback, Go operation, or arbitrary cycle collector is
// introduced; the compiler separately proves acyclic cell stores.
type RecursivePointerDropCell=std::cell::RefCell<std::mem::ManuallyDrop<RecursivePointerDropQueue>>;
struct RecursivePointerDropQueue {
    draining: bool,
    pending: Vec<Box<dyn std::any::Any>>,
}
std::thread_local! {
    static RECURSIVE_POINTER_DROP_QUEUE: RecursivePointerDropCell =
        const { std::cell::RefCell::new(std::mem::ManuallyDrop::new(RecursivePointerDropQueue {
            draining:false, pending:Vec::new()
        })) };
}
struct RecursivePointerDropDrain<'a> {
    queue:&'a RecursivePointerDropCell,
    complete:bool,
}
impl RecursivePointerDropDrain<'_> {
    fn drain(&mut self){
        loop{
            let next=self.queue.borrow_mut().pending.pop();
            match next{
                Some(header)=>drop(header),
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
impl Drop for RecursivePointerDropDrain<'_> {
    fn drop(&mut self){
        if !self.complete{self.drain();}
    }
}
pub(crate) fn drop_recursive_pointer<T:'static>(header:Ptr<T>){
    if header.is_nil(){return;}
    RECURSIVE_POINTER_DROP_QUEUE.with(|queue|{
        {
            let mut state=queue.borrow_mut();
            state.pending.push(Box::new(header));
            if state.draining{return;}
            state.draining=true;
        }
        let mut drain=RecursivePointerDropDrain{queue,complete:false};
        drain.drain();
    });
}

#[cfg(test)]
mod recursive_pointer_drop_tests {
    use super::*;
    use std::rc::Weak;
    // Match the generated nominal shell's exact header representation and
    // destruction path. Observe actual location owners, not drop counters.
    struct Shell(Ptr<Shell>);
    impl Clone for Shell { fn clone(&self)->Self{Self(self.0.clone())} }
    impl Default for Shell { fn default()->Self{Self(Ptr::default())} }
    impl Drop for Shell { fn drop(&mut self){drop_recursive_pointer(std::mem::take(&mut self.0));} }

    type Probes=Vec<Weak<dyn Location<Shell>>>;
    fn chain(n:usize)->(Shell,Probes) {
        let mut head=Shell::default();
        let mut probes=Vec::new();
        for _ in 0..n{
            let next=Ptr::new(head);
            probes.push(Rc::downgrade(&next.0.as_ref().unwrap().location));
            head=Shell(next);
        }
        (head,probes)
    }
    fn empty_queue(){
        RECURSIVE_POINTER_DROP_QUEUE.with(|queue|{
            let state=queue.borrow();
            assert!(!state.draining&&state.pending.is_empty());
        });
    }
    #[test]
    fn ordinary_recursive_pointer_deep_last_owner_reclaims_actual_locations(){
        std::thread::Builder::new().stack_size(256*1024).spawn(||{
            let (head,probes)=chain(65536);
            assert!(probes.iter().all(|owner|owner.upgrade().is_some()));
            let alias=head.clone();
            drop(head);
            assert!(probes.iter().all(|owner|owner.upgrade().is_some()));
            drop(alias);
            assert!(probes.iter().all(|owner|owner.upgrade().is_none()));
            empty_queue();
        }).unwrap().join().unwrap();
    }

    struct LateProbe(Probes);
    impl Drop for LateProbe{
        fn drop(&mut self){
            assert!(self.0.iter().all(|owner|owner.upgrade().is_none()));
            empty_queue();
        }
    }
    std::thread_local! {
        static LATE_PROBES:RefCell<LateProbe> = const { RefCell::new(LateProbe(Vec::new())) };
        static LATE_OWNER:RefCell<Option<Shell>> = const { RefCell::new(None) };
    }
    #[test]
    fn ordinary_recursive_pointer_reclaims_during_thread_local_teardown(){
        // Initialize the probes' destructor first; release the later
        // actual owner before checking every Weak location. The queue's
        // non-destructing const TLS must remain usable.
        std::thread::Builder::new().stack_size(256*1024).spawn(||{
            let (head,probes)=chain(65536);
            LATE_PROBES.with(|slot|slot.borrow_mut().0=probes);
            LATE_OWNER.with(|slot|*slot.borrow_mut()=Some(head));
            empty_queue();
        }).unwrap().join().unwrap();
    }
}

impl<T: 'static> PartialEq for Ptr<T> {
    fn eq(&self, other: &Self) -> bool {
        self.same(other)
    }
}

impl<T: 'static> Eq for Ptr<T> {}

impl<T: 'static> std::hash::Hash for Ptr<T> {
    fn hash<H: std::hash::Hasher>(&self, state: &mut H) {
        match &self.0 {
            None => std::hash::Hash::hash(&0u8, state),
            Some(place) => {
                std::hash::Hash::hash(&1u8, state);
                std::hash::Hash::hash(&Rc::as_ptr(&place.identity.root), state);
                std::hash::Hash::hash(&place.identity.steps, state);
            }
        }
    }
}

/// An array is an ordinary Go value. Cloning copies each element. Taking
/// a slice of an addressable array instead uses a Place<Array<T,N>>.
#[derive(Clone)]
pub struct Array<T, const N: usize>(pub [T; N]);

impl<T: Default, const N: usize> Default for Array<T, N> {
    fn default() -> Self {
        Self(std::array::from_fn(|_| T::default()))
    }
}

impl<T: 'static, const N: usize> Array<T, N> {
    pub fn len(&self) -> i64 {
        i64::try_from(N).expect("Go array length out of range")
    }

    pub fn cap(&self) -> i64 {
        self.len()
    }

    pub fn index_place(owner: &Place<Self>, index: i64) -> Place<T> {
        match usize::try_from(index) {
            Ok(i) if i < N => Self::element(owner, i),
            _ => Place::invalid("array index out of range"),
        }
    }

    fn element(owner: &Place<Self>, index: usize) -> Place<T> {
        owner.element(index, |v, i| &v.0[i], |v, i| &mut v.0[i])
    }
}

impl<T: Clone, const N: usize> Array<T, N> {
    pub fn get(&self, index: i64) -> T {
        let i = usize::try_from(index).expect("array index out of range");
        self.0.get(i).expect("array index out of range").clone()
    }
}

trait SliceBacking<T: 'static> {
    fn element(&self, index: usize) -> Place<T>;
    fn array_window_identity(&self, offset: usize, len: usize) -> Identity;
    fn diagnostic_data_address(&self, offset: usize) -> usize;
}

struct VecBacking<T: 'static> {
    slot: Place<Vec<T>>,
}

impl<T: 'static> SliceBacking<T> for VecBacking<T> {
    fn element(&self, index: usize) -> Place<T> {
        self.slot.element(index, |v, i| &v[i], |v, i| &mut v[i])
    }

    fn array_window_identity(&self, offset: usize, len: usize) -> Identity {
        self.slot.identity.child(Step::Window(offset, len))
    }

    fn diagnostic_data_address(&self, offset: usize) -> usize {
        let mut address = None;
        self.slot.location.read(&mut |v| {
            assert!(offset <= v.len(), "slice diagnostic offset exceeds actual backing");
            // Diagnostic only: empty Vecs have a nonnull representation
            // pointer, and a one-past pointer is never dereferenced.
            address = Some(v.as_ptr().wrapping_add(offset) as usize);
        });
        address.expect("missing slice backing diagnostic address")
    }
}

struct ArrayBacking<T: 'static, const N: usize> {
    slot: Place<Array<T, N>>,
}

impl<T: 'static, const N: usize> SliceBacking<T> for ArrayBacking<T, N> {
    fn element(&self, index: usize) -> Place<T> {
        Array::element(&self.slot, index)
    }

    fn array_window_identity(&self, offset: usize, len: usize) -> Identity {
        if offset == 0 && len == N {
            // Converting a full view back to its actual array must preserve
            // equality with the original array pointer.
            self.slot.identity.clone()
        } else {
            self.slot.identity.child(Step::Window(offset, len))
        }
    }

    fn diagnostic_data_address(&self, offset: usize) -> usize {
        assert!(offset <= N, "slice diagnostic offset exceeds actual array backing");
        // Use the existing physical element location rather than reading
        // an array view snapshot that could have a temporary address.
        if N == 0 { return self.slot.location.diagnostic_address(); }
        if offset < N { return self.element(offset).location.diagnostic_address(); }
        self.element(N - 1).location.diagnostic_address()
            .checked_add(std::mem::size_of::<T>())
            .expect("slice diagnostic one-past address overflow")
    }
}

/// Nil or a separately copied slice descriptor over fixed backing storage.
/// Allocation creates all cap elements, even the tail not currently visible.
pub struct Slice<T: 'static> {
    backing: Option<Rc<dyn SliceBacking<T>>>,
    offset: usize,
    len: usize,
    cap: usize,
}

impl<T: 'static> Clone for Slice<T> {
    fn clone(&self) -> Self {
        Self {
            backing: self.backing.clone(),
            offset: self.offset,
            len: self.len,
            cap: self.cap,
        }
    }
}

impl<T: 'static> Default for Slice<T> {
    fn default() -> Self {
        Self {
            backing: None,
            offset: 0,
            len: 0,
            cap: 0,
        }
    }
}

fn nonnegative(value: i64, message: &'static str) -> usize {
    usize::try_from(value).unwrap_or_else(|_| panic!("{}", message))
}

fn go_int(value: usize) -> i64 {
    i64::try_from(value).expect("Go int overflow")
}

impl<T: 'static> Slice<T> {
    pub fn literal(values: Vec<T>) -> Self {
        let n = values.len();
        let _ = go_int(n);
        Self {
            backing: Some(Rc::new(VecBacking { slot: Place::new(values) })),
            offset: 0,
            len: n,
            cap: n,
        }
    }

    pub fn is_nil(&self) -> bool {
        self.backing.is_none()
    }

    pub fn len(&self) -> i64 {
        go_int(self.len)
    }

    pub fn cap(&self) -> i64 {
        go_int(self.cap)
    }

    fn diagnostic_data_address(&self) -> usize {
        match &self.backing {
            None => 0,
            Some(backing) => backing.diagnostic_data_address(self.offset),
        }
    }

    /// Go's pinned built-in slice diagnostic prints the sampled header,
    /// not its elements. Report the actual Rust representation address;
    /// process addresses are not comparable literally across Go/Rust.
    /// The emitter admits only nonzero-width ordinary scalar elements.
    pub fn diagnostic_header_bytes(&self) -> Vec<u8> {
        assert!(std::mem::size_of::<T>() > 0, "zero-size slice diagnostic unsupported");
        let address = self.diagnostic_data_address();
        format!("[{}/{}]0x{address:x}", self.len, self.cap).into_bytes()
    }

    /// Stage the base descriptor and evaluated index as a place. No bounds
    /// panic until the actual load/store/address operation.
    pub fn index_place(&self, index: i64) -> Place<T> {
        match usize::try_from(index) {
            Ok(i) if i < self.len => self.backing_element(i),
            _ => Place::invalid("slice index out of range"),
        }
    }

    fn backing_element(&self, index: usize) -> Place<T> {
        debug_assert!(index < self.cap);
        self.backing
            .as_ref()
            .expect("missing slice backing")
            .element(self.offset + index)
    }

    pub fn view(&self, low: Option<i64>, high: Option<i64>, max: Option<i64>) -> Self {
        let low = nonnegative(low.unwrap_or(0), "slice bounds out of range");
        let high = nonnegative(high.unwrap_or_else(|| self.len()), "slice bounds out of range");
        let max = nonnegative(max.unwrap_or_else(|| self.cap()), "slice bounds out of range");
        assert!(low <= high && high <= max && max <= self.cap, "slice bounds out of range");
        Self {
            backing: self.backing.clone(),
            // The pinned Go compiler masks the pointer delta when
            // result capacity is zero. Retain this immediate source
            // data location; a zero-capacity view has no accessible
            // tail, and later growing append allocates new backing.
            offset: if max == low { self.offset } else { self.offset + low },
            len: high - low,
            cap: max - low,
        }
    }

    pub fn from_array<const N: usize>(
        array: &Place<Array<T, N>>,
        low: Option<i64>,
        high: Option<i64>,
        max: Option<i64>,
    ) -> Self {
        // Slicing a pointer-to-array implicitly dereferences it; validate
        // even if the requested slice is empty. This is a slice operation,
        // not deferred evaluation of an assignment target.
        array.validate();
        let whole = Self {
            backing: Some(Rc::new(ArrayBacking { slot: array.clone() })),
            offset: 0,
            len: N,
            cap: N,
        };
        whole.view(low, high, max)
    }
}

impl<T: Clone + 'static> Slice<T> {
    pub fn get(&self, index: i64) -> T {
        self.index_place(index).load()
    }

    pub fn set(&self, index: i64, value: T) {
        self.index_place(index).store(value);
    }

    pub fn copy_from(&self, source: &Self) -> i64 {
        let n = self.len.min(source.len);
        // Snapshot elements before any write, including overlapping array
        // views or views with distinct adapters for the same Go storage.
        let values: Vec<T> = (0..n).map(|i| source.backing_element(i).load()).collect();
        for (i, value) in values.into_iter().enumerate() {
            self.backing_element(i).store(value);
        }
        go_int(n)
    }

    pub fn to_vec(&self) -> Vec<T> {
        (0..self.len).map(|i| self.backing_element(i).load()).collect()
    }
}

// A live typed array view over the prefix of a captured slice descriptor.
// Internal location visitation copies the current array value, projects on
// that copy, and writes back to the same backing. With no Go callback inside
// this scope, this implements value reads and writes without a Rust aliasing
// reference. Pointer element identity is flattened independently above.
struct SliceArrayLocation<T: Clone + 'static, const N: usize> {
    source: Slice<T>,
}

impl<T: Clone + 'static, const N: usize> Location<Array<T, N>> for SliceArrayLocation<T, N> {
    fn read(&self, f: &mut dyn FnMut(&Array<T, N>)) {
        let value = self.source.to_array::<N>();
        f(&value);
    }

    fn write(&self, f: &mut dyn FnMut(&mut Array<T, N>)) {
        let mut value = self.source.to_array::<N>();
        f(&mut value);
        for (i, item) in value.0.into_iter().enumerate() {
            self.source.backing_element(i).store(item);
        }
    }

    fn diagnostic_address(&self) -> usize {
        // A non-empty array view begins at the current live backing
        // element, not at the temporary Array value that read() visits.
        // Zero-size Go pointees are excluded from this first formatter.
        // Public zero-sized pointer diagnostics remain excluded by the
        // typed emitter and Ptr formatter. A nonnil zero-cap slice
        // of this private view still has a real descriptor address.
        if N == 0 { return self.source.diagnostic_data_address(); }
        self.source.backing_element(0).location.diagnostic_address()
    }
}

impl<T: Clone + 'static> Slice<T> {
    /// Conversion to an array value copies the actual first N Go values.
    pub fn to_array<const N: usize>(&self) -> Array<T, N> {
        assert!(N <= self.len, "slice length is shorter than array conversion");
        Array(std::array::from_fn(|i| self.backing_element(i).load()))
    }

    /// Conversion to an array pointer instead retains exactly the live slice
    /// backing and its offset. A nil slice converted to *[0]T is nil; a
    /// non-nil empty slice gives a non-nil pointer. Zero-sized address equality
    /// is still outside the generic backend's qualified identity operations.
    pub fn array_ptr<const N: usize>(&self) -> Ptr<Array<T, N>> {
        assert!(N <= self.len, "slice length is shorter than array pointer conversion");
        let Some(backing) = &self.backing else {
            return Ptr::default();
        };
        Ptr(Some(Place {
            location: Rc::new(SliceArrayLocation::<T, N> { source: self.clone() }),
            identity: backing.array_window_identity(self.offset, N),
        }))
    }
}

impl<T: Default + 'static> Slice<T> {
    pub fn make(len: i64, cap: i64) -> Self {
        let len = nonnegative(len, "invalid slice length");
        let cap = nonnegative(cap, "invalid slice capacity");
        assert!(len <= cap, "slice length exceeds capacity");
        let values: Vec<T> = (0..cap).map(|_| T::default()).collect();
        Self {
            backing: Some(Rc::new(VecBacking { slot: Place::new(values) })),
            offset: 0,
            len,
            cap,
        }
    }

    pub fn clear(&self) {
        for i in 0..self.len {
            self.backing_element(i).store(T::default());
        }
    }
}

impl<T: Clone + Default + 'static> Slice<T> {
    /// The lowering supplies Go target capacity policy, including Go element
    /// layout width/scan and the qualified heap-growth profile when cap is
    /// observable. Rust Vec capacity is never used as Go capacity.
    pub fn append_values(
        mut self,
        values: Vec<T>,
        grow: impl FnOnce(usize, usize) -> usize,
    ) -> Self {
        if values.is_empty() {
            return self;
        }
        let new_len = self.len.checked_add(values.len()).expect("append length overflow");
        let _ = go_int(new_len);
        if new_len > self.cap {
            let cap = grow(self.cap, new_len);
            assert!(cap >= new_len, "invalid Go capacity policy");
            let next = Self::make(go_int(new_len), go_int(cap));
            for i in 0..self.len {
                next.backing_element(i).store(self.backing_element(i).load());
            }
            for (i, value) in values.into_iter().enumerate() {
                next.backing_element(self.len + i).store(value);
            }
            return next;
        }
        for (i, value) in values.into_iter().enumerate() {
            self.backing_element(self.len + i).store(value);
        }
        self.len = new_len;
        self
    }

    pub fn append_slice(self, tail: &Self, grow: impl FnOnce(usize, usize) -> usize) -> Self {
        self.append_values(tail.to_vec(), grow)
    }
}

// Ordinary two-value array and slice ranges capture the source value once.
// Slice elements are loaded from the live backing on each next step; arrays
// copy their value, while a pointer-to-array reads the actual live location.
// Index-only array/slice ranges are lowered by the frontend to a count loop
// and never call these element loaders.
pub struct SliceRange<T: 'static> {
    source: Slice<T>,
    next: i64,
}

impl<T: 'static> Default for SliceRange<T> {
    fn default() -> Self {
        Self { source: Slice::default(), next: 0 }
    }
}

impl<T: 'static> Slice<T> {
    pub fn range(&self) -> SliceRange<T> {
        SliceRange { source: self.clone(), next: 0 }
    }
}

impl<T: Clone + 'static> Iterator for SliceRange<T> {
    type Item = (i64, T);

    fn next(&mut self) -> Option<Self::Item> {
        let index = self.next;
        if index >= self.source.len() {
            return None;
        }
        self.next += 1;
        Some((index, self.source.get(index)))
    }
}

pub struct ArrayRange<T, const N: usize> {
    source: Array<T, N>,
    next: usize,
}

impl<T: Default, const N: usize> Default for ArrayRange<T, N> {
    fn default() -> Self {
        Self { source: Array::default(), next: 0 }
    }
}

impl<T, const N: usize> Array<T, N> {
    pub fn range(self) -> ArrayRange<T, N> {
        ArrayRange { source: self, next: 0 }
    }
}

impl<T: Clone, const N: usize> Iterator for ArrayRange<T, N> {
    type Item = (i64, T);

    fn next(&mut self) -> Option<Self::Item> {
        let index = self.next;
        let value = self.source.0.get(index)?.clone();
        self.next += 1;
        Some((go_int(index), value))
    }
}

pub struct ArrayPtrRange<T: 'static, const N: usize> {
    source: Ptr<Array<T, N>>,
    next: usize,
}

impl<T: 'static, const N: usize> Default for ArrayPtrRange<T, N> {
    fn default() -> Self {
        Self { source: Ptr::default(), next: 0 }
    }
}

impl<T: 'static, const N: usize> Ptr<Array<T, N>> {
    pub fn range_array(&self) -> ArrayPtrRange<T, N> {
        ArrayPtrRange { source: self.clone(), next: 0 }
    }
}

impl<T: Clone + 'static, const N: usize> Iterator for ArrayPtrRange<T, N> {
    type Item = (i64, T);

    fn next(&mut self) -> Option<Self::Item> {
        let index = self.next;
        if index >= N {
            return None;
        }
        let value = Array::index_place(&self.source.deref_place(), go_int(index)).load();
        self.next += 1;
        Some((go_int(index), value))
    }
}

// The explicit checked private bounded value append profile proves
// that chosen capacity and growth backing identity have no observer.
// This is ample geometric capacity only, not an approximation of Go's
// allocator or a general growth rule for ordinary append.
pub(crate) fn private_bounded_value_capacity(old: usize, new_len: usize, maximum: usize) -> usize {
    assert!(maximum > 0 && maximum <= 4096 && old < new_len && new_len <= maximum,
        "unproved private bounded append length");
    let doubled = old.checked_mul(2).expect("private bounded append capacity overflow");
    doubled.max(1).min(maximum).max(new_len)
}

/// Go 1.26.3 linux/amd64 heap-growth policy, parameterized by the
/// authenticated Go allocator size-class table and the concrete *Go* element
/// width/scan property. The typed frontend selects the corresponding qualified
/// heap profile when capacity is observable; this helper is not a Rust layout
/// approximation. The existing append.go provider uses the same growth and
/// rounding, with runtime-specific representation factored out.
pub fn qualified_heap_capacity(
    old: usize,
    new_len: usize,
    go_width: usize,
    scan: bool,
    go_classes: &[usize],
) -> usize {
    assert!(new_len > old, "heap growth requires additional capacity");
    if go_width == 0 {
        return new_len;
    }
    let doubled = old.saturating_mul(2);
    let mut cap = old;
    if new_len > doubled {
        cap = new_len;
    } else if old < 256 {
        cap = doubled;
    } else {
        while cap < new_len {
            cap = cap.checked_add(cap.saturating_add(768) / 4)
                .expect("append capacity overflow");
        }
    }
    let requested = cap.checked_mul(go_width).expect("append allocation overflow");
    let rounded = if requested <= 32760 {
        let header = if scan && requested > 512 { 8 } else { 0 };
        let total = requested.checked_add(header).expect("append allocation overflow");
        let class = go_classes.partition_point(|&x| x < total);
        go_classes.get(class).copied().expect("missing authenticated Go size class") - header
    } else {
        requested.checked_add(8191).expect("append allocation overflow") & !8191
    };
    let capacity = rounded / go_width;
    assert!(capacity >= new_len, "invalid authenticated Go size class");
    capacity
}

