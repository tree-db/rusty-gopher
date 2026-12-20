#[path = "go_int_pipeline.rs"]
mod go_int_pipeline;
use go_int_pipeline::Input;
use std::{io::Write as _, sync::{Arc,Mutex,mpsc::sync_channel},thread};
fn main() {
    let mutant = std::env::args().any(|a| a == "--hold-lock");
    thread::scope(|scope| {
        let (src, rx) = sync_channel(0);
        let shared = Arc::new(Mutex::new(rx));
        let a = Arc::clone(&shared);
        let (first_tx, first_rx) = sync_channel(0);
        let (entered, announced) = sync_channel(0);
        scope.spawn(move || {
            if mutant {
                let guard = a.lock().unwrap();
                let value = guard.recv().unwrap();
                entered.send(()).unwrap();
                first_tx.send(value).unwrap();
                drop(guard);
            } else {
                let value = Input::Shared(a).receive().unwrap();
                entered.send(()).unwrap();
                first_tx.send(value).unwrap();
            }
        });
        src.send(1).unwrap();
        announced.recv().unwrap();
        println!("A read; its downstream is waiting for B");
        std::io::stdout().flush().unwrap();
        let (second_tx, second_rx) = sync_channel(0);
        scope.spawn(move || second_tx.send(Input::Shared(shared).receive().unwrap()).unwrap());
        src.send(2).unwrap();
        assert_eq!(second_rx.recv().unwrap(), 2);
        assert_eq!(first_rx.recv().unwrap(), 1);
    });
}
