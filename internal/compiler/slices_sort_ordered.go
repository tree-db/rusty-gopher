package compiler

// Go's ordered builtin integer and string comparisons are total orders.
// Values that compare equal are indistinguishable for this subset, so the
// algorithm's internal swaps are not observable (unlike SortFunc).
const orderedSliceSortRuntime = `
impl<T: Ord> Slice<T> {
    pub(crate) fn sort_ordered(&self) {
        if self.len < 2 { return; }
        let mut store = self.store.as_ref().unwrap().borrow_mut();
        store[self.off..self.off+self.len].sort_unstable();
    }
}
`
