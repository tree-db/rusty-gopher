
use std::cell::RefCell;
use std::rc::Rc;
use crate::go_slice::Slice;

type Link = Option<Rc<RefCell<Node>>>;

struct Node {
    next: Link,
    value: i64,
}

impl Drop for Node {
    fn drop(&mut self) {
        // Collapse the unique prefix without recursive Rc destruction. At
        // a shared node release only our edge; that node's actual last
        // owner will invoke this same teardown later. Nothing in this
        // closed, single-threaded representation can clone a link here.
        let mut rest = self.next.take();
        while let Some(rc) = rest {
            match Rc::try_unwrap(rc) {
                Ok(cell) => {
                    let mut node = cell.into_inner();
                    rest = node.next.take();
                    // node's destructor now sees None, so each loop
                    // iteration has constant destructor stack depth.
                }
                Err(_) => break,
            }
        }
    }
}

// Like a Go List struct, cloning the header copies the two pointers.
// It does not clone the pointed-to nodes or detach their mutable links.
#[derive(Clone, Default)]
pub(crate) struct List {
    head: Link,
    tail: Link,
}

impl List {
    pub(crate) fn push(&mut self, value: i64) {
        let node = Some(Rc::new(RefCell::new(Node { next: None, value })));
        if let Some(tail) = self.tail.as_ref() {
            tail.borrow_mut().next = node.clone();
        } else {
            self.head = node.clone();
        }
        self.tail = node;
    }

    pub(crate) fn yield_iter(&self) -> impl Iterator<Item=i64> + use<> {
        let mut current = self.head.clone();
        let mut started = false;
        std::iter::from_fn(move || {
            // Read the previously yielded node's next *after* running user
            // code. Appending via a shallow copy can change this next link.
            if started {
                let next = current.as_ref()?.borrow().next.clone();
                current = next;
            }
            started = true;
            let value = current.as_ref()?.borrow().value;
            Some(value)
        })
    }

    pub(crate) fn collect_yield(&self) -> Slice<i64> {
        let data: Vec<_> = self.yield_iter().collect();
        if data.is_empty() { Slice::default() } else { Slice::literal(data) }
    }
}
