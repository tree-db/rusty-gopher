// Native owner adapter for the exact pinned stock math/rand NewSource.
// The seed table and Seeded kernel above are the SAME authenticated Go
// compatibility fragments used by the existing legacy source provider.
// Keep the language identities separate: a Source interface points to its
// mutable rngSource, each freshly allocated *Rand is a different wrapper.
// This provider is single-threaded and intentionally has no global RNG.
use std::cell::Cell;
use std::rc::Rc;
use crate::go_interface::{BoxBuilder, EqualityFault, InterfaceValue, MethodKey, TypeInfo, TypeKey};

#[derive(Clone)]
struct SourceHandle(Rc<Seeded>);

impl SourceHandle {
    fn new(seed: i64) -> Self {
        Self(Rc::new(Seeded::new(seed)))
    }
    fn same(&self, rhs: &Self) -> bool {
        Rc::ptr_eq(&self.0, &rhs.0)
    }
    fn seed(&self, seed: i64) {
        // Mutate the original generator, never substitute a different
        // shared owner. All existing interface and Rand aliases see it.
        self.0.0.replace(Seeded::new(seed).0.into_inner());
    }
    fn int63(&self) -> i64 {
        (self.0.state_word() & 0x7fff_ffff_ffff_ffff) as i64
    }
    fn uint64(&self) -> u64 {
        self.0.uint64()
    }
    fn intn(&self, bound: i64) -> i64 {
        self.0.intn(bound)
    }
    fn int63n(&self, bound: i64) -> i64 {
        assert!(bound > 0, "invalid argument to Int63n");
        let n = bound as u64;
        // Public Int63n ALWAYS uses the 63-bit primitive, even for small
        // bounds. Do not substitute Intn, whose stock 31-bit path differs.
        if n.is_power_of_two() {
            return ((self.int63() as u64) & (n - 1)) as i64;
        }
        let range = 1u64 << 63;
        let max = range - 1 - range % n;
        loop {
            let v = self.int63() as u64;
            if v <= max { return (v % n) as i64; }
        }
    }
}

#[derive(Clone, Copy)]
pub(crate) struct SourceKeys {
    pub int63: MethodKey,
    pub seed: MethodKey,
    pub uint64: MethodKey,
}

fn source_same(left: &SourceHandle, right: &SourceHandle) -> Result<bool, EqualityFault> {
    Ok(left.same(right))
}
fn source_key(_: &SourceHandle) -> Result<(), EqualityFault> {
    // The actual dynamic stock rngSource is a non-nil pointer, so it is
    // comparable without examining a generator word or invoking a draw.
    Ok(())
}
fn source_int63(source: &SourceHandle, (): ()) -> i64 {
    source.int63()
}
fn source_seed(source: &SourceHandle, (seed,): (i64,)) {
    source.seed(seed);
}
fn source_uint64(source: &SourceHandle, (): ()) -> u64 {
    source.uint64()
}

pub(crate) fn new_source(seed: i64, keys: SourceKeys) -> InterfaceValue {
    let concrete = TypeInfo {
        key: TypeKey::NATIVE_RAND_SOURCE,
        name: "*rand.rngSource",
        comparable: true,
    };
    // Stock NewSource's private concrete type implements the FULL
    // canonical Source64 method set, even when statically returned as Source.
    BoxBuilder::new(concrete, SourceHandle::new(seed), &[keys.int63, keys.seed, keys.uint64])
        .comparable(source_same)
        .key_validator(source_key)
        .method::<(), i64>(keys.int63, source_int63)
        .method::<(i64,), ()>(keys.seed, source_seed)
        .method::<(), u64>(keys.uint64, source_uint64)
        .finish()
}

struct RandState {
    source: SourceHandle,
    // Retain the wrapper-local cursor independently of Source identity.
    // Read itself is not enabled by this first provider. Stock Rand.Seed
    // clears readPos only; Source.Seed never clears a wrapper's cursor.
    read_val: Cell<i64>,
    read_pos: Cell<i8>,
}

/// Canonical opaque Go *rand.Rand. Cloning copies the pointer, not the
/// generator or wrapper. No zero Rand value/private field is fabricated.
#[derive(Clone, Default)]
pub(crate) struct RandHandle(Option<Rc<RandState>>);

impl RandHandle {
    pub(crate) fn new(source: &InterfaceValue) -> Self {
        // The checked IR provider proves this dynamic family before emission;
        // this downcast is only the native representation invariant.
        let source = source.assert_concrete::<SourceHandle>(TypeKey::NATIVE_RAND_SOURCE)
            .expect("checked native rand.Source lost its original stock owner");
        Self(Some(Rc::new(RandState {
            source, read_val: Cell::new(0), read_pos: Cell::new(0),
        })))
    }

    fn state(&self) -> &RandState {
        self.0.as_deref().expect("nil Go *rand.Rand")
    }

    pub(crate) fn is_nil(&self) -> bool { self.0.is_none() }

    pub(crate) fn same(&self, rhs: &Self) -> bool {
        match (&self.0, &rhs.0) {
            (None, None) => true,
            (Some(a), Some(b)) => Rc::ptr_eq(a, b),
            _ => false,
        }
    }

    pub(crate) fn seed(&self, seed: i64) {
        let wrapper = self.state();
        wrapper.source.seed(seed);
        wrapper.read_pos.set(0);
    }

    pub(crate) fn uint64(&self) -> u64 { self.state().source.uint64() }
    pub(crate) fn intn(&self, bound: i64) -> i64 { self.state().source.intn(bound) }
    pub(crate) fn int63n(&self, bound: i64) -> i64 { self.state().source.int63n(bound) }
}
