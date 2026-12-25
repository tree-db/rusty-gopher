#[path = "go_channel_generic.rs"]
mod go_channel;
use go_channel::Chan;
use std::panic::{catch_unwind, AssertUnwindSafe};
use std::sync::mpsc;
use std::thread;
use std::time::{Duration, Instant};

fn until(mut condition: impl FnMut() -> bool) {
    let deadline = Instant::now() + Duration::from_secs(3);
    while !condition() {
        assert!(Instant::now() < deadline, "channel operation did not enter waiting state");
        thread::yield_now();
    }
}

#[test]
fn channel_headers_zero_size_and_buffered_drain() {
    let nil = Chan::<[u8;0]>::default();
    assert!(nil.is_nil());
    assert_eq!((nil.len(), nil.cap()), (0,0));
    assert!(nil.same(&Chan::default()));
    let z = Chan::<[u8;0]>::make(2);
    assert!(!z.is_nil());
    assert!(z.same(&z.clone()));
    assert!(!z.same(&Chan::make(2)));
    z.send([]);
    z.send([]);
    assert_eq!((z.len(), z.cap()), (2,2));
    assert_eq!(z.recv(), ([],true));
    z.close();
    assert_eq!((z.len(), z.cap()), (1,2));
    assert_eq!(z.recv(), ([],true));
    assert_eq!(z.recv(), ([],false));
    assert_eq!((z.len(), z.cap()), (0,2));

    let q = Chan::<i64>::make(3);
    let alias = q.clone();
    q.send(41);
    alias.send(42);
    alias.close();
    assert_eq!((q.len(), q.cap()), (2,3));
    assert_eq!(q.recv(), (41,true));
    assert_eq!(alias.recv(), (42,true));
    assert_eq!(q.recv(), (0,false));
    let mut zero_calls = 0;
    q.recv_with(|| { zero_calls += 1; 0 });
    assert_eq!(zero_calls, 1);
    let live=Chan::<i64>::make(1);
    live.send(9);
    assert_eq!(live.recv_with(|| { zero_calls += 1; 0 }), (9,true));
    assert_eq!(zero_calls, 1);
    assert!(catch_unwind(AssertUnwindSafe(|| q.close())).is_err());
    assert!(catch_unwind(AssertUnwindSafe(|| q.send(3))).is_err());
    assert!(catch_unwind(AssertUnwindSafe(|| nil.close())).is_err());
    assert!(catch_unwind(|| Chan::<i64>::make(-1)).is_err());
}

#[test]
fn synchronous_channel_send_waits_for_actual_receive() {
    let q = Chan::<i64>::make(0);
    let producer = q.clone();
    let (signal,done)=mpsc::channel();
    let join=thread::spawn(move || { producer.send(73); signal.send(()).unwrap(); });
    until(|| q.waiting_counts().0==1);
    assert!(done.try_recv().is_err());
    assert_eq!((q.len(),q.cap()),(0,0));
    assert_eq!(q.recv(),(73,true));
    done.recv_timeout(Duration::from_secs(3)).unwrap();
    join.join().unwrap();
}

#[test]
fn full_buffer_send_waits_for_space() {
    let q=Chan::<i64>::make(1);
    q.send(1);
    let producer=q.clone();
    let (signal,done)=mpsc::channel();
    let join=thread::spawn(move || { producer.send(2); signal.send(()).unwrap(); });
    until(|| q.waiting_counts().1==1);
    assert!(done.try_recv().is_err());
    assert_eq!(q.len(),1);
    assert_eq!(q.recv(),(1,true));
    done.recv_timeout(Duration::from_secs(3)).unwrap();
    join.join().unwrap();
    assert_eq!(q.recv(),(2,true));
}

#[test]
fn close_wakes_unpaired_send_and_empty_receive() {
    let q=Chan::<i64>::make(0);
    let producer=q.clone();
    let (signal,done)=mpsc::channel();
    let join=thread::spawn(move || {
        let failed=catch_unwind(AssertUnwindSafe(||producer.send(7))).is_err();
        signal.send(failed).unwrap();
    });
    until(|| q.waiting_counts().0==1);
    q.close();
    assert!(done.recv_timeout(Duration::from_secs(3)).unwrap());
    join.join().unwrap();
    assert_eq!(q.recv(),(0,false));

    let q=Chan::<i64>::make(1);
    let receiver=q.clone();
    let (signal,done)=mpsc::channel();
    let join=thread::spawn(move ||signal.send(receiver.recv()).unwrap());
    until(|| q.waiting_counts().2==1);
    q.close();
    assert_eq!(done.recv_timeout(Duration::from_secs(3)).unwrap(),(0,false));
    join.join().unwrap();
}

#[test]
fn atomic_select_registration_claim_and_loser_cleanup() {
    use go_channel::{select_lock, SelectTicket, ReceiveSlot, ReceiveResult, SendResult};
    let a=Chan::<i64>::make(0);
    let b=Chan::<i64>::make(0);
    let slot_a=ReceiveSlot::new();
    let slot_b=ReceiveSlot::new();
    let t=SelectTicket::new();
    let g=select_lock();
    assert!(!a.ready_recv(&g)&&!b.ready_recv(&g));
    assert!(a.register_recv(&g,&t,0,&slot_a));
    assert!(b.register_recv(&g,&t,1,&slot_b));
    drop(g);
    let g=select_lock();
    assert!(a.ready_send(&g)&&b.ready_send(&g));
    assert!(matches!(b.commit_send(&g,23),SendResult::Sent));
    assert!(!a.ready_send(&g)); // even before cancellation loser is inactive
    drop(g);
    assert_eq!(t.wait().index,1);
    let g=select_lock();
    let c1=a.cancel(&g,&t);let c2=b.cancel(&g,&t);
    drop(g);drop(c1);drop(c2);
    assert!(matches!(slot_b.take(),ReceiveResult::Value(23)));
    let a2=a.clone();
    let w=thread::spawn(move||a2.send(31));
    assert_eq!(a.recv(),(31,true));
    w.join().unwrap();
}

#[test]
fn one_ticket_cannot_pair_with_itself() {
    use go_channel::{select_lock, SelectTicket, ReceiveSlot, ReceiveResult};
    let q=Chan::<i64>::make(0);
    let slot=ReceiveSlot::new();
    let t=SelectTicket::new();
    let g=select_lock();
    assert!(q.register_send(&g,&t,0,12).is_ok());
    assert!(q.register_recv(&g,&t,1,&slot));
    drop(g);
    // A separate real operation is required to claim either registration.
    assert_eq!(q.recv(),(12,true));
    assert_eq!(t.wait().index,0);
    let g=select_lock();
    assert!(!q.ready_send(&g)&&!q.ready_recv(&g));
    let c=q.cancel(&g,&t);drop(g);drop(c);
    q.close();
    let g=select_lock();
    assert!(q.ready_send(&g)&&q.ready_recv(&g));
    assert!(matches!(q.commit_recv(&g),ReceiveResult::Closed));
    drop(g);
}

#[test]
fn closed_send_and_receive_share_one_ticket() {
    use go_channel::{select_lock,SelectTicket,ReceiveSlot,ReceiveResult,SendResult};
    let q=Chan::<i64>::make(0);
    let t=SelectTicket::new();
    let slot=ReceiveSlot::new();
    let g=select_lock();
    assert!(q.register_send(&g,&t,0,7).is_ok());
    assert!(q.register_recv(&g,&t,1,&slot));
    drop(g);
    q.close();
    let chosen=t.wait();
    if chosen.index==0 {assert!(chosen.closed_send);} else {
        assert_eq!(chosen.index,1);assert!(!chosen.closed_send);
        assert!(matches!(slot.take(),ReceiveResult::Closed));
    }
    let g=select_lock();
    assert!(matches!(q.commit_send(&g,8),SendResult::Closed(8)));
    let c=q.cancel(&g,&t); drop(g);drop(c);
}
