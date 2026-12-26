// Generic single-threaded Go map semantics. Storage is deliberately simple
// and equality-driven: Go comparable keys include floats (NaN never equals
// itself), pointer identity, and dynamic interface keys. Rust Hash/Eq is not
// imposed on every Go-comparable value. The typed lowering supplies pure
// comparability/equality operations for exactly the declared Go key type.
// This is a correctness baseline, not a performance or iteration-order claim.
#![allow(dead_code)]

use std::cell::RefCell;
use std::rc::Rc;

pub struct KeyOps<K> {
    validate: fn(&K),
    equal: fn(&K, &K) -> bool,
}

impl<K> Clone for KeyOps<K> {
    fn clone(&self) -> Self {
        *self
    }
}

impl<K> Copy for KeyOps<K> {}

impl<K> KeyOps<K> {
    pub fn new(validate: fn(&K), equal: fn(&K, &K) -> bool) -> Self {
        Self { validate, equal }
    }

    fn check(&self, key: &K) {
        (self.validate)(key)
    }

    fn matches(&self, left: &K, right: &K) -> bool {
        (self.equal)(left, right)
    }
}

/// Use only for the typed concrete Go keys for which the backend has
/// established that Rust PartialEq implements Go equality (including the
/// chosen pointer-size/canonical representation proof).
pub fn concrete_key_ops<K: PartialEq>() -> KeyOps<K> {
    KeyOps::new(|_| {}, |left, right| left == right)
}

struct Entry<K, V> {
    id: u64,
    key: K,
    value: V,
}

struct Backing<K, V> {
    entries: Vec<Entry<K, V>>,
    next_id: u64,
}

impl<K, V> Backing<K, V> {
    fn new() -> Self {
        Self { entries: Vec::new(), next_id: 0 }
    }

    fn next_id(&mut self) -> u64 {
        let id = self.next_id;
        self.next_id = self.next_id.checked_add(1).expect("Go map entry identity exhausted");
        id
    }

    fn index(&self, key: &K, ops: &KeyOps<K>) -> Option<usize> {
        self.entries.iter().position(|entry| ops.matches(&entry.key, key))
    }
}

/// A map is nil or a copied reference to its backing. Reading an element
/// copies the Go value, and replacing it updates the map entry, never an
/// addressable place or a reference returned to the Go caller.
pub struct Map<K, V> {
    backing: Option<Rc<RefCell<Backing<K, V>>>>,
}

impl<K, V> Clone for Map<K, V> {
    fn clone(&self) -> Self {
        Self { backing: self.backing.clone() }
    }
}

impl<K, V> Default for Map<K, V> {
    fn default() -> Self {
        Self { backing: None }
    }
}

impl<K, V> Map<K, V> {
    /// The Go map size hint changes only allocation, not the visible map
    /// value or order contract. The first implementation does not reserve the
    /// requested amount or expose a fabricated map capacity.
    pub fn make(_hint: i64) -> Self {
        Self { backing: Some(Rc::new(RefCell::new(Backing::new()))) }
    }

    pub fn is_nil(&self) -> bool {
        self.backing.is_none()
    }

    pub fn interface_diagnostic_data_address(&self)->usize{
        self.backing.as_ref().map_or(0,|backing|Rc::as_ptr(backing) as usize)
    }

    pub fn len(&self) -> i64 {
        match &self.backing {
            None => 0,
            Some(backing) => i64::try_from(backing.borrow().entries.len()).expect("Go map length overflow"),
        }
    }

    pub fn put(&self, key: K, value: V, ops: &KeyOps<K>) {
        let mut backing = self.backing.as_ref().expect("assignment to entry in nil map").borrow_mut();
        ops.check(&key);
        if let Some(i) = backing.index(&key, ops) {
            // Equivalent keys can have distinct representations (e.g. +0
            // versus -0). Replace the stored key together with the value;
            // iteration order/key representation outside Go guarantees is
            // not a parity claim.
            backing.entries[i].key = key;
            backing.entries[i].value = value;
        } else {
            let id = backing.next_id();
            backing.entries.push(Entry { id, key, value });
        }
    }

    pub fn delete(&self, key: &K, ops: &KeyOps<K>) {
        // Dynamic interface comparability is checked even when the map is
        // nil or empty, rather than only when equality happens to be invoked.
        ops.check(key);
        if let Some(backing) = &self.backing {
            let mut backing = backing.borrow_mut();
            if let Some(i) = backing.index(key, ops) {
                backing.entries.swap_remove(i);
            }
        }
    }

    pub fn clear(&self) {
        if let Some(backing) = &self.backing {
            // Keep the entry identity counter monotonic: an iterator from
            // before clear cannot mistake a new entry for the removed one.
            backing.borrow_mut().entries.clear();
        }
    }
}

impl<K, V: Clone + Default> Map<K, V> {
    pub fn lookup(&self, key: &K, ops: &KeyOps<K>) -> (V, bool) {
        ops.check(key);
        if let Some(backing) = &self.backing {
            let backing = backing.borrow();
            if let Some(i) = backing.index(key, ops) {
                return (backing.entries[i].value.clone(), true);
            }
        }
        (V::default(), false)
    }

    pub fn get(&self, key: &K, ops: &KeyOps<K>) -> V {
        self.lookup(key, ops).0
    }
}

/// A range is over the actual live map, not a frozen list of values. Choose
/// a permitted Go iteration order by capturing entry identities once; later
/// removal skips the old entry, updates are visible, and newly inserted
/// entries are omitted (one of Go's allowed insertion behaviors). No map
/// borrow is held during the loop body or its callbacks.
pub struct MapRange<K, V> {
    map: Map<K, V>,
    ids: Vec<u64>,
    next: usize,
}

impl<K, V> Map<K, V> {
    pub fn range(&self) -> MapRange<K, V> {
        let ids = match &self.backing {
            None => Vec::new(),
            Some(backing) => backing.borrow().entries.iter().map(|entry| entry.id).collect(),
        };
        MapRange { map: self.clone(), ids, next: 0 }
    }
}

impl<K, V> Default for MapRange<K, V> {
    fn default() -> Self {
        Self { map: Map::default(), ids: Vec::new(), next: 0 }
    }
}

impl<K, V> MapRange<K, V> {
    fn next_id(&mut self) -> Option<u64> {
        let backing = self.map.backing.as_ref()?;
        while let Some(&id) = self.ids.get(self.next) {
            self.next += 1;
            if backing.borrow().entries.iter().any(|entry| entry.id == id) {
                return Some(id);
            }
        }
        None
    }

    pub fn advance(&mut self) -> bool {
        self.next_id().is_some()
    }
}

impl<K: Clone, V> MapRange<K, V> {
    pub fn next_key(&mut self) -> Option<K> {
        let id = self.next_id()?;
        let backing = self.map.backing.as_ref()?.borrow();
        backing.entries.iter().find(|entry| entry.id == id).map(|entry| entry.key.clone())
    }
}

impl<K: Clone, V: Clone> Iterator for MapRange<K, V> {
    type Item = (K, V);

    fn next(&mut self) -> Option<Self::Item> {
        let id = self.next_id()?;
        let backing = self.map.backing.as_ref()?.borrow();
        backing.entries.iter().find(|entry| entry.id == id)
            .map(|entry| (entry.key.clone(), entry.value.clone()))
    }
}
