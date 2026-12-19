
use std::cell::RefCell;
use std::collections::VecDeque;
use std::io::Write as _;
use std::rc::Rc;

struct Queue<T> {
    capacity: usize,
    values: VecDeque<T>,
    closed: bool,
}

#[derive(Clone)]
pub struct Channel<T>(Rc<RefCell<Queue<T>>>);

impl<T: Default> Channel<T> {
    pub fn new(capacity: usize) -> Self {
        Self(Rc::new(RefCell::new(Queue {capacity, values: VecDeque::with_capacity(capacity), closed: false})))
    }

    pub fn can_send(&self) -> bool {
        let q = self.0.borrow();
        !q.closed && q.values.len() < q.capacity
    }

    pub fn can_recv(&self) -> bool {
        let q = self.0.borrow();
        q.closed || !q.values.is_empty()
    }

    pub fn send(&self, value: T) {
        let mut q = self.0.borrow_mut();
        assert!(!q.closed && q.values.len() < q.capacity, "violated compiled channel send proof");
        q.values.push_back(value);
    }

    pub fn recv(&self) -> T {
        let mut q = self.0.borrow_mut();
        if let Some(value) = q.values.pop_front() { value }
        else {
            assert!(q.closed, "violated compiled channel receive proof");
            T::default()
        }
    }

    pub fn close(&self) {
        let mut q = self.0.borrow_mut();
        assert!(!q.closed, "violated compiled channel close proof");
        q.closed = true;
    }

    pub fn drain(&self) -> Option<T> {
        let mut q = self.0.borrow_mut();
        assert!(q.closed, "violated compiled channel range proof");
        q.values.pop_front()
    }
}

pub fn write_line(line: &[u8]) {
    let _ = std::io::stdout().lock().write_all(line);
}
