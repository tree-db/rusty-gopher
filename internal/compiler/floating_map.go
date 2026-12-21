package compiler

import "go/types"

// Keep the existing key validation for named/nested maps and other key types.
// This is the ordinary unnamed binary64 map with already-lowered scalar values.
func plainBinary64Map(t types.Type) *types.Map {
	m, _ := t.(*types.Map)
	if m == nil || m.Key() != types.Typ[types.Float64] || !genericScalar(m.Elem()) {
		return nil
	}
	return m
}

// Use an ordinary comparable key for reflexive numeric entries, and retain
// each NaN as its own entry. NaN values can count toward len and can be
// cleared, but are not reachable by equal-key lookup or deletion.
const goBinary64MapRuntime = `
#[derive(Debug)]
struct Binary64MapData<V> {
    numeric: BTreeMap<u64, V>,
    non_reflexive: Vec<(f64, V)>,
}

#[derive(Clone, Debug)]
pub struct Binary64Map<V>(Option<Rc<RefCell<Binary64MapData<V>>>>);

impl<V> Default for Binary64Map<V> {
    fn default() -> Self { Self(None) }
}

fn binary64_key(key: f64) -> Option<u64> {
    if key.is_nan() { None }
    else if key == 0.0 { Some(0) } // Both signed zeroes are the same Go key.
    else { Some(key.to_bits()) }
}

impl<V: Clone + Default> Binary64Map<V> {
    pub fn literal(items: Vec<(f64, V)>) -> Self {
        let map = Self(Some(Rc::new(RefCell::new(Binary64MapData {
            numeric: BTreeMap::new(), non_reflexive: Vec::new(),
        }))));
        for (key, value) in items { map.put(key, value); }
        map
    }

    pub fn is_nil(&self) -> bool { self.0.is_none() }

    pub fn len(&self) -> i64 {
        self.0.as_ref().map_or(0, |row| {
            let row = row.borrow();
            (row.numeric.len() + row.non_reflexive.len()) as i64
        })
    }

    pub fn get_ok(&self, key: &f64) -> (V, bool) {
        if let (Some(row), Some(key)) = (self.0.as_ref(), binary64_key(*key)) {
            if let Some(value) = row.borrow().numeric.get(&key) {
                return (value.clone(), true);
            }
        }
        (V::default(), false)
    }

    pub fn get(&self, key: &f64) -> V { self.get_ok(key).0 }

    pub fn put(&self, key: f64, value: V) {
        let mut row = self.0.as_ref().expect("assignment to entry in nil map").borrow_mut();
        if let Some(numeric) = binary64_key(key) {
            row.numeric.insert(numeric, value);
        } else {
            row.non_reflexive.push((key, value));
        }
    }

    pub fn delete(&self, key: &f64) {
        if let (Some(row), Some(key)) = (self.0.as_ref(), binary64_key(*key)) {
            row.borrow_mut().numeric.remove(&key);
        }
    }

    pub fn clear(&self) {
        if let Some(row) = &self.0 {
            let mut row = row.borrow_mut();
            row.numeric.clear();
            row.non_reflexive.clear();
        }
    }
}
`
