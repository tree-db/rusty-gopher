#[path = "go_memory.rs"]
mod go_memory;
use go_memory::{Array, Place, Ptr, Slice};

fn exact_minimum(_: usize, len: usize) -> usize {
    len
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
