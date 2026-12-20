
use std::sync::{Arc, Mutex, mpsc::{Receiver, RecvError}};

pub enum Input {
    Owned(Receiver<i64>),
    Shared(Arc<Mutex<Receiver<i64>>>),
}

impl Input {
    pub fn receive(&self) -> Result<i64, RecvError> {
        match self {
            Self::Owned(receiver) => receiver.recv(),
            Self::Shared(receiver) => {
                let held = receiver.lock().expect("non-panicking receive section");
                held.recv()
            }
        }
    } // any receive guard is gone before computation or output send
}
