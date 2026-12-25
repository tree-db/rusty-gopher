#[path = "go_memory.rs"]
mod go_memory;
use go_memory::{Array, Place, Ptr, Slice};

fn exact_minimum(_: usize, len: usize) -> usize {
    len
}

// Observe the selected runtime's private growth policy in this kernel
// unit, not the translated Go program. Count actual growth callback
// executions and the old full visible values copied; no Go capacity
// equality is claimed even when the final chosen cap equals maximum.
#[test]
fn private_bounded_value_growth_is_geometric_and_preserves_values() {
    for maximum in [1usize, 3, 17, 4095, 4096] {
        let mut slice = Slice::<usize>::default();
        let mut growths = 0usize;
        let mut copied = 0usize;
        for value in 0..maximum {
            slice = slice.append_values(vec![value], |old, new_len| {
                growths += 1;
                copied = copied.checked_add(old).unwrap();
                let cap = go_memory::private_bounded_value_capacity(old, new_len, maximum);
                assert!(cap >= new_len && cap <= maximum);
                cap
            });
            assert_eq!(slice.len(), (value + 1) as i64);
            assert!(slice.cap() <= maximum as i64);
        }
        assert_eq!(slice.to_vec(), (0..maximum).collect::<Vec<_>>());
        let mut bound = 1usize;
        let mut ceiling_growths = 1usize;
        while bound < maximum {
            bound = bound.checked_mul(2).unwrap();
            ceiling_growths += 1;
        }
        assert!(growths <= ceiling_growths);
        assert!(copied < 2 * maximum);
    }
}

#[test]
fn private_bounded_value_growth_rejects_unproved_lengths() {
    for (old, new_len, maximum) in [(3, 4, 3), (2, 2, 3), (0, 1, 0), (0, 1, 4097)] {
        assert!(std::panic::catch_unwind(||
            go_memory::private_bounded_value_capacity(old, new_len, maximum)).is_err());
    }
}

#[test]
fn copied_slice_header_views_and_overlap_are_live() {
    let s = Slice::make(3, 6);
    s.set(0, 1);
    s.set(1, 2);
    s.set(2, 3);
    let header = s.clone();
    let extended = s.clone().append_values(vec![4, 5], exact_minimum);
    assert_eq!((header.len(), extended.len(), extended.cap()), (3, 5, 6));
    let full = header.view(Some(0), Some(5), None);
    assert_eq!(full.to_vec(), vec![1, 2, 3, 4, 5]);
    assert_eq!(full.view(Some(1), Some(5), None).copy_from(&full), 4);
    assert_eq!(full.to_vec(), vec![1, 1, 2, 3, 4]);
    let clipped = full.view(Some(0), Some(3), Some(3));
    let grown = clipped.append_slice(&header, exact_minimum);
    assert_eq!(grown.to_vec(), vec![1, 1, 2, 1, 1, 2]);
    grown.set(0, 99);
    assert_eq!(full.get(0), 1);
}

#[test]
fn nil_empty_and_hidden_slots_remain_distinct() {
    let nil = Slice::<i32>::default();
    assert!(nil.view(Some(0), Some(0), None).is_nil());
    let empty = Slice::<i32>::make(0, 0);
    assert!(!empty.is_nil());
    let s = Slice::make(2, 4).append_values(vec![11, 22], exact_minimum);
    let short = s.view(None, Some(2), None);
    short.clear();
    assert_eq!(s.to_vec(), vec![0, 0, 11, 22]);
}

#[derive(Clone, Default)]
struct Row {
    array: Array<i64, 3>,
    slice: Slice<i64>,
    scalar: i64,
}

#[test]
fn value_struct_copy_and_projected_array_storage_are_distinct() {
    let original = Place::new(Row {
        array: Array([1, 2, 3]),
        slice: Slice::literal(vec![8, 9]),
        scalar: 5,
    });
    let clone = Place::new(original.load());
    let arr = original.field(0, |r| &r.array, |r| &mut r.array);
    let direct = Array::index_place(&arr, 1).address();
    let view = Slice::from_array(&arr, None, None, None);
    let via_slice = view.index_place(1).address();
    assert!(direct.same(&via_slice));
    view.set(1, 17);
    original.load().slice.set(0, 21);
    assert_eq!(clone.load().array.get(1), 2);
    assert_eq!(clone.load().slice.get(0), 21);
    arr.store(Array([4, 5, 6]));
    assert_eq!(view.get(1), 5);
    assert_eq!(direct.deref_place().load(), 5);
    let field = original.field(2, |r| &r.scalar, |r| &mut r.scalar);
    let p = field.address();
    original.store(Row::default());
    p.deref_place().store(31);
    assert_eq!(original.load().scalar, 31);
    assert_eq!(clone.load().scalar, 5);
    assert!(Ptr::<i64>::default().is_nil());
}

#[test]
fn element_pointer_and_old_backing_survive_header_reallocation() {
    let s = Slice::literal(vec![3, 5]);
    let p = s.index_place(0).address();
    let grown = s.clone().append_values(vec![7], exact_minimum);
    grown.set(0, 100);
    assert_eq!(p.deref_place().load(), 3);
    p.deref_place().store(19);
    assert_eq!(s.get(0), 19);
    assert_eq!(grown.get(0), 100);
}

#[test]
fn ranges_distinguish_array_values_from_array_and_slice_aliases() {
    let slot = Place::new(Array([2, 3, 5]));
    let mut values = slot.load().range();
    let mut pointers = slot.address().range_array();
    let slice = Slice::from_array(&slot, None, None, None);
    let mut views = slice.range();
    assert_eq!(values.next(), Some((0, 2)));
    assert_eq!(pointers.next(), Some((0, 2)));
    assert_eq!(views.next(), Some((0, 2)));
    slice.set(1, 13);
    assert_eq!(values.next(), Some((1, 3)));
    assert_eq!(pointers.next(), Some((1, 13)));
    assert_eq!(views.next(), Some((1, 13)));
}

#[test]
fn slice_to_array_value_and_array_pointer_have_distinct_copy_and_alias_semantics() {
    let owner = Place::new(Array([2, 3, 5, 7]));
    let all = Slice::from_array(&owner, None, None, None);
    let full = all.array_ptr::<4>();
    assert!(full.same(&owner.address()));
    let view = all.view(Some(1), Some(4), None);
    let value = view.to_array::<2>();
    let ptr = view.array_ptr::<2>();
    let same = all.view(Some(1), Some(3), Some(3)).array_ptr::<2>();
    assert!(ptr.same(&same));
    let place = ptr.deref_place();
    let element = Array::index_place(&place, 0).address();
    assert!(element.same(&all.index_place(1).address()));
    place.store(Array([13, 17]));
    assert_eq!(all.to_vec(), vec![2, 13, 17, 7]);
    assert_eq!(value.get(0), 3);
    let re_view = Slice::from_array(&ptr.deref_place(), None, None, None);
    assert!(re_view.index_place(1).address().same(&all.index_place(2).address()));
    let nil = Slice::<i64>::default();
    assert!(nil.array_ptr::<0>().is_nil());
    assert!(!Slice::<i64>::make(0, 0).array_ptr::<0>().is_nil());
}

#[test]
fn pointer_diagnostic_address_is_actual_backing_and_alias_stable() {
    let nil = Ptr::<i64>::default();
    assert_eq!(nil.diagnostic_address_bytes().as_slice(), b"0x0");
    let root = Ptr::new(7i64);
    let another = Ptr::new(7i64);
    assert_ne!(root.diagnostic_address_bytes().as_slice(), b"0x0");
    assert_eq!(root.diagnostic_address_bytes(), root.clone().diagnostic_address_bytes());
    assert_ne!(root.diagnostic_address_bytes(), another.diagnostic_address_bytes());

    let backing = Slice::literal(vec![10i64, 20, 30, 40]);
    let window = backing.view(Some(1), Some(3), None);
    let array = window.array_ptr::<2>();
    assert_eq!(array.diagnostic_address_bytes(), backing.index_place(1).address().diagnostic_address_bytes());
    let second = Array::index_place(&array.deref_place(), 1).address();
    assert_eq!(second.diagnostic_address_bytes(), backing.index_place(2).address().diagnostic_address_bytes());
    assert_ne!(array.diagnostic_address_bytes(), second.diagnostic_address_bytes());

    #[derive(Clone)]
    struct Record { first: i32, second: i64 }
    let nested = Slice::literal(vec![Record { first: 2, second: 3 }, Record { first: 4, second: 5 }]);
    let owner = nested.array_ptr::<2>();
    let view_element = Array::index_place(&owner.deref_place(), 1);
    let view_field = view_element.field(1, |r| &r.second, |r| &mut r.second).address();
    let actual_field = nested.index_place(1).field(1, |r| &r.second, |r| &mut r.second).address();
    assert_eq!(view_field.diagnostic_address_bytes(), actual_field.diagnostic_address_bytes());
    assert_eq!(actual_field.diagnostic_address_bytes(), actual_field.clone().diagnostic_address_bytes());

    #[derive(Clone)]
    struct Container { values: Slice<i64> }
    let inner = Slice::literal(vec![7i64, 8]);
    let containers = Slice::literal(vec![Container { values: inner.clone() }]);
    let snapshot = containers.array_ptr::<1>();
    let clone_header = Array::index_place(&snapshot.deref_place(), 0)
        .field(0, |r| &r.values, |r| &mut r.values).load();
    assert_eq!(clone_header.index_place(1).address().diagnostic_address_bytes(),
        inner.index_place(1).address().diagnostic_address_bytes());
}
