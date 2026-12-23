// A retained value stack whose cursor can be restored. Runtime glue only:
// the compiler must first prove the unchanged Go constructor, relevant method
// bodies and a closed payload/field-use graph. In particular the storage
// vector length/capacity and addresses are not independently observable.
#[derive(Clone)]
struct Slot<T> {
    value: T,
    next: i64,
}

pub(crate) struct RetainedStack<T> {
    entries: Vec<Slot<T>>,
    index: i64,
    limit: i64,
}

impl<T> RetainedStack<T> {
    pub(crate) fn new() -> Self {
        Self { entries: Vec::new(), index: -1, limit: -1 }
    }

    pub(crate) fn push(&mut self, value: T) {
        let entry = Slot { value, next: self.index };
        self.index = self.index.max(self.limit).wrapping_add(1);
        let i = usize::try_from(self.index).expect("negative retained stack index");
        if i < self.entries.len() {
            self.entries[i] = entry;
        } else {
            // The closed reachable cursor/index invariant makes i == len
            // here. The original append still adds only one block.
            self.entries.push(entry);
        }
    }

    pub(crate) fn empty(&self) -> bool {
        self.index < 0
    }

    pub(crate) fn current_index(&self) -> i64 {
        self.index
    }

    pub(crate) fn saved_limit(&self) -> i64 {
        self.limit
    }

    pub(crate) fn set_current_index(&mut self, index: i64) {
        self.index = index;
    }

    pub(crate) fn save(&mut self) -> (i64, i64) {
        let saved = (self.index, self.limit);
        if self.index > self.limit {
            self.limit = self.index;
        }
        saved
    }

    pub(crate) fn restore(&mut self, index: i64, limit: i64) {
        self.index = index;
        self.limit = limit;
    }
}

impl<T: Clone> RetainedStack<T> {
    pub(crate) fn pop(&mut self) -> T {
        // Do not truncate or take the block: a saved branch still owns
        // this backing slot even after its current cursor advances.
        let saved = self.entries[usize::try_from(self.index).expect("negative retained stack index")].clone();
        self.index = saved.next;
        saved.value
    }

    pub(crate) fn top(&self) -> T {
        self.value_at(self.index)
    }

    pub(crate) fn value_at(&self, index: i64) -> T {
        self.entries[usize::try_from(index).expect("negative retained stack index")].value.clone()
    }
}

// Keep the interpreter's retained path metadata distinct from its user data.
// Reads keep this tag until the original, separately checked assertion.
#[derive(Clone)]
pub(crate) enum PathSlot<T> {
    Frame(T),
    Depth(i64),
}
