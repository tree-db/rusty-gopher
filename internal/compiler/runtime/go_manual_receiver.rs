// The generated boundary has already checked that T is a finite owned
// Go value. This is a short-lived view of the sampled Go pointer header,
// not a Rust mutable reference into a RefCell, an owned pointer, a
// snapshot with delayed writeback, or a private native resource.
use crate::go_memory::Ptr;

pub struct ReadWriteReceiver<'a, T: 'static> {
    pointer: &'a Ptr<T>,
}

impl<'a, T: 'static> ReadWriteReceiver<'a, T> {
    pub(crate) fn from_ptr(pointer: &'a Ptr<T>) -> Self {
        Self { pointer }
    }

    pub fn is_nil(&self) -> bool {
        self.pointer.is_nil()
    }

    // Dereference only when the handwritten body asks for an operation.
    // Calling an ordinary Go pointer-receiver method with nil is legal;
    // actual nil dereference keeps the original runtime Place behavior.
    pub fn store(&self, value: T) {
        self.pointer.deref_place().store(value);
    }
}

impl<T: Clone + 'static> ReadWriteReceiver<'_, T> {
    pub fn load(&self) -> T {
        self.pointer.deref_place().load()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::go_memory::Place;

    #[test]
    fn same_sampled_place_and_nil_header() {
        let place = Place::new(3u32);
        let pointer = place.address();
        let alias = pointer.clone();
        let receiver = ReadWriteReceiver::from_ptr(&pointer);
        assert!(!receiver.is_nil());
        assert_eq!(receiver.load(), 3);
        alias.deref_place().store(9);
        assert_eq!(receiver.load(), 9);
        receiver.store(17);
        assert_eq!(place.load(), 17);
        assert_eq!(alias.deref_place().load(), 17);
        let nil = Ptr::<u32>::default();
        assert!(ReadWriteReceiver::from_ptr(&nil).is_nil());
    }
}
