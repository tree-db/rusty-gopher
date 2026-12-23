#[path = "go_map.rs"]
mod go_map;
use go_map::{concrete_key_ops, KeyOps, Map};

#[path = "go_memory.rs"]
mod go_memory;
use go_memory::{Place, Ptr, Slice};

#[test]
fn copied_map_handles_and_values_keep_distinct_transfer_semantics() {
    let nil = Map::<i64, Slice<i64>>::default();
    let keys = concrete_key_ops::<i64>();
    assert!(nil.is_nil());
    assert_eq!(nil.len(), 0);
    assert!(!nil.lookup(&4, &keys).1);
    let map = Map::make(4);
    let other = map.clone();
    let data = Slice::literal(vec![2, 3, 5]);
    map.put(7, data.clone(), &keys);
    let value = other.get(&7, &keys);
    value.set(1, 13);
    assert_eq!(data.get(1), 13);
    other.put(7, Slice::literal(vec![8]), &keys);
    assert_eq!(map.get(&7, &keys).len(), 1);
    assert_eq!(data.len(), 3);
    other.delete(&7, &keys);
    assert!(!map.lookup(&7, &keys).1);
    assert!(!map.is_nil());
}

#[test]
fn float_key_equality_does_not_force_nan_reflexivity() {
    let keys = concrete_key_ops::<f64>();
    let map = Map::<f64, i64>::make(0);
    map.put(0.0, 1, &keys);
    map.put(-0.0, 2, &keys);
    assert_eq!(map.len(), 1);
    assert_eq!(map.get(&0.0, &keys), 2);
    map.put(f64::NAN, 3, &keys);
    map.put(f64::NAN, 4, &keys);
    assert_eq!(map.len(), 3);
    assert_eq!(map.lookup(&f64::NAN, &keys), (0, false));
    let mut values = map.range().map(|(_, value)| value).collect::<Vec<_>>();
    values.sort();
    assert_eq!(values, vec![2, 3, 4]);
}

#[test]
fn range_observes_updates_and_skips_deleted_entries_without_borrowing_body() {
    let map = Map::<i64, i64>::make(0);
    let keys = concrete_key_ops::<i64>();
    map.put(1, 10, &keys);
    map.put(2, 20, &keys);
    map.put(3, 30, &keys);
    let mut range = map.range();
    map.put(1, 100, &keys);
    map.delete(&2, &keys);
    map.put(4, 40, &keys);
    let mut rows = range.by_ref().collect::<Vec<_>>();
    rows.sort();
    assert_eq!(rows, vec![(1, 100), (3, 30)]);
    assert_eq!(map.len(), 3);
    let mut range = map.range();
    map.clear();
    map.put(8, 80, &keys);
    assert!(range.next().is_none());
    assert_eq!(map.len(), 1);
}

#[test]
fn projected_pointer_keys_use_go_location_identity() {
    let slot = Place::new((5i64, 7i64));
    let a = slot.field(0, |x| &x.0, |x| &mut x.0).address();
    let b = slot.field(0, |x| &x.0, |x| &mut x.0).address();
    let c = slot.field(1, |x| &x.1, |x| &mut x.1).address();
    let keys = concrete_key_ops::<Ptr<i64>>();
    let map = Map::<Ptr<i64>, i64>::make(0);
    map.put(a.clone(), 3, &keys);
    map.put(b.clone(), 4, &keys);
    map.put(c, 7, &keys);
    assert_eq!(map.len(), 2);
    b.deref_place().store(100);
    assert_eq!(map.get(&a, &keys), 4);
}

#[derive(Clone, Default)]
struct NominalKey {
    typed_tag: u8,
    value: i64,
}

#[test]
fn typed_key_operations_preserve_distinct_nominal_identity() {
    let keys = KeyOps::new(|_: &NominalKey| {}, |a, b| a.typed_tag == b.typed_tag && a.value == b.value);
    let map = Map::<NominalKey, i64>::make(2);
    map.put(NominalKey { typed_tag: 1, value: 10 }, 5, &keys);
    map.put(NominalKey { typed_tag: 2, value: 10 }, 7, &keys);
    assert_eq!(map.len(), 2);
    assert_eq!(map.get(&NominalKey { typed_tag: 1, value: 10 }, &keys), 5);
    assert_eq!(map.get(&NominalKey { typed_tag: 2, value: 10 }, &keys), 7);
}

#[test]
fn range_can_observe_only_keys_or_only_row_presence() {
    let map = Map::<i64, i64>::make(0);
    let keys = concrete_key_ops::<i64>();
    map.put(1, 10, &keys);
    map.put(2, 20, &keys);
    let mut keys_only = map.range();
    let mut present = map.range();
    let mut observed = vec![keys_only.next_key().unwrap(), keys_only.next_key().unwrap()];
    observed.sort();
    assert_eq!(observed, vec![1, 2]);
    assert!(keys_only.next_key().is_none());
    assert!(present.advance());
    assert!(present.advance());
    assert!(!present.advance());
}
