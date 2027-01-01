// Ordinary typed Go channels and a correctness-first atomic broker.
// A process-wide broker serializes readiness, registration, transfer,
// claim and cancellation. Values remain in typed channel state; no
// erased global payload and no unsafe Send assertion.
#![allow(dead_code)]

use std::collections::VecDeque;
use std::sync::{Arc, Condvar, Mutex, MutexGuard};

static BROKER: Mutex<()> = Mutex::new(());

pub struct SelectGuard {
    _guard: MutexGuard<'static, ()>,
}
pub fn select_lock() -> SelectGuard {
    SelectGuard { _guard: BROKER.lock().unwrap_or_else(|p| p.into_inner()) }
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct SelectChoice {
    pub index: usize,
    pub closed_send: bool,
}
struct TicketInner {
    choice: Mutex<Option<SelectChoice>>,
    changed: Condvar,
}
#[derive(Clone)]
pub struct SelectTicket(Arc<TicketInner>);
impl SelectTicket {
    pub fn new() -> Self {
        Self(Arc::new(TicketInner { choice: Mutex::new(None), changed: Condvar::new() }))
    }
    fn same(&self, other: &Self) -> bool { Arc::ptr_eq(&self.0, &other.0) }
    fn pending(&self, _guard: &SelectGuard) -> bool {
        self.0.choice.lock().unwrap_or_else(|p| p.into_inner()).is_none()
    }
    fn claim(&self, _guard: &SelectGuard, index: usize, closed_send: bool) {
        let mut c = self.0.choice.lock().unwrap_or_else(|p| p.into_inner());
        assert!(c.is_none(), "select ticket already chosen");
        *c = Some(SelectChoice { index, closed_send });
        self.0.changed.notify_all();
    }
    /// Never wait for another ticket while holding SelectGuard.
    pub fn wait(&self) -> SelectChoice {
        let mut c = self.0.choice.lock().unwrap_or_else(|p| p.into_inner());
        loop {
            if let Some(choice) = *c { return choice; }
            c = self.0.changed.wait(c).unwrap_or_else(|p| p.into_inner());
        }
    }
}

pub enum ReceiveResult<T> {
    Value(T),
    Closed,
    NotReady,
}
pub enum SendResult<T> {
    Sent,
    Closed(T),
    NotReady(T),
}
pub struct ReceiveSlot<T>(Arc<Mutex<Option<ReceiveResult<T>>>>);
impl<T> Clone for ReceiveSlot<T> {
    fn clone(&self) -> Self { Self(self.0.clone()) }
}
impl<T> ReceiveSlot<T> {
    pub fn new() -> Self { Self(Arc::new(Mutex::new(None))) }
    fn put(&self, _guard: &SelectGuard, result: ReceiveResult<T>) {
        let mut state = self.0.lock().unwrap_or_else(|p| p.into_inner());
        assert!(state.is_none(), "receive result already published");
        *state = Some(result);
    }
    /// The winning ticket has been observed and the broker released.
    pub fn take(&self) -> ReceiveResult<T> {
        self.0.lock().unwrap_or_else(|p| p.into_inner()).take().expect("missing selected receive")
    }
}

struct PendingSend<T> {
    ticket: SelectTicket,
    index: usize,
    value: T,
}
struct PendingRecv<T> {
    ticket: SelectTicket,
    index: usize,
    slot: ReceiveSlot<T>,
}
/// All removed losing values and receive metadata are returned to the
/// caller. They are dropped only after that caller releases the broker.
pub struct Cancellation<T> {
    sends: Vec<T>,
    receives: Vec<PendingRecv<T>>,
}
impl<T> Cancellation<T> {
    fn new() -> Self { Self { sends: Vec::new(), receives: Vec::new() } }
}

struct State<T> {
    buffered: VecDeque<T>,
    sends: VecDeque<PendingSend<T>>,
    receives: VecDeque<PendingRecv<T>>,
    // Keep a matched receive registration alive until the waiter cancels
    // under a new broker guard; its typed result/metadata never becomes
    // a last-reference drop during transition.
    retired_receives: VecDeque<PendingRecv<T>>,
    closed: bool,
}
struct Shared<T> {
    capacity: usize,
    state: Mutex<State<T>>,
}
impl<T> Shared<T> {
    fn lock(&self, _guard: &SelectGuard) -> MutexGuard<'_, State<T>> {
        self.state.lock().unwrap_or_else(|p| p.into_inner())
    }
}

fn live(ticket: &SelectTicket, guard: &SelectGuard, exclude: Option<&SelectTicket>) -> bool {
    !exclude.is_some_and(|other| ticket.same(other)) && ticket.pending(guard)
}
fn live_send<T>(s: &State<T>, guard: &SelectGuard, exclude: Option<&SelectTicket>) -> bool {
    s.sends.iter().any(|p| live(&p.ticket, guard, exclude))
}
fn live_recv<T>(s: &State<T>, guard: &SelectGuard, exclude: Option<&SelectTicket>) -> bool {
    s.receives.iter().any(|p| live(&p.ticket, guard, exclude))
}
// Keep waiter queue order between distinct waiting tickets. Multiple
// ready cases of the same ticket on this channel are separate lottery
// entries, not biased by their registration's source order.
fn choose_sender<T>(s: &State<T>, guard: &SelectGuard) -> Option<usize> {
    let first = s.sends.iter().find(|p| live(&p.ticket, guard, None))?;
    let count = s.sends.iter().filter(|p| p.ticket.same(&first.ticket)).count();
    let chosen = select_uniform(count);
    s.sends.iter().enumerate().filter(|(_,p)| p.ticket.same(&first.ticket)).nth(chosen).map(|(i,_)| i)
}
fn choose_receiver<T>(s: &State<T>, guard: &SelectGuard) -> Option<usize> {
    let first = s.receives.iter().find(|p| live(&p.ticket, guard, None))?;
    let count = s.receives.iter().filter(|p| p.ticket.same(&first.ticket)).count();
    let chosen = select_uniform(count);
    s.receives.iter().enumerate().filter(|(_,p)| p.ticket.same(&first.ticket)).nth(chosen).map(|(i,_)| i)
}
fn send_ready<T>(shared: &Shared<T>, s: &State<T>, guard: &SelectGuard, exclude: Option<&SelectTicket>) -> bool {
    s.closed || live_recv(s,guard,exclude) || (shared.capacity != 0 && s.buffered.len() < shared.capacity)
}
fn recv_ready<T>(s: &State<T>, guard: &SelectGuard, exclude: Option<&SelectTicket>) -> bool {
    s.closed || !s.buffered.is_empty() || live_send(s,guard,exclude)
}

/// Nil or a shared Go channel identity. Logical queue length remains
/// distinct even for zero-sized elements.
pub struct Chan<T>(Option<Arc<Shared<T>>>);
impl<T> Clone for Chan<T> {
    fn clone(&self) -> Self { Self(self.0.clone()) }
}
impl<T> Default for Chan<T> {
    fn default() -> Self { Self(None) }
}
impl<T> Chan<T> {
    pub fn make(capacity: i64) -> Self {
        let capacity = usize::try_from(capacity).expect("makechan: size out of range");
        let mut buffered = VecDeque::new();
        buffered.try_reserve_exact(capacity).expect("makechan: size out of range");
        Self(Some(Arc::new(Shared {
            capacity,
            state: Mutex::new(State { buffered, sends: VecDeque::new(), receives: VecDeque::new(),
                retired_receives: VecDeque::new(), closed: false }),
        })))
    }
    pub fn is_nil(&self) -> bool { self.0.is_none() }
    // Ordinary terminal panic only: the direct interface data word is
    // the real handle identity, never the address of this descriptor.
    pub(crate) fn terminal_panic_data_pointer(&self) -> *const () {
        self.0.as_ref().map_or(std::ptr::null(), |shared| Arc::as_ptr(shared).cast::<()>())
    }
    pub fn same(&self, other: &Self) -> bool {
        match (&self.0, &other.0) {
            (None, None) => true,
            (Some(a), Some(b)) => Arc::ptr_eq(a,b),
            _ => false,
        }
    }
    pub fn len(&self) -> i64 {
        let guard = select_lock();
        self.0.as_ref().map_or(0, |shared| {
            i64::try_from(shared.lock(&guard).buffered.len()).expect("Go channel length overflow")
        })
    }
    pub fn cap(&self) -> i64 {
        self.0.as_ref().map_or(0, |shared| i64::try_from(shared.capacity).expect("Go channel capacity overflow"))
    }

    pub fn ready_send(&self, guard: &SelectGuard) -> bool {
        let Some(shared)=&self.0 else { return false; };
        let state=shared.lock(guard);
        send_ready(shared,&state,guard,None)
    }
    pub fn ready_recv(&self, guard: &SelectGuard) -> bool {
        let Some(shared)=&self.0 else { return false; };
        let state=shared.lock(guard);
        recv_ready(&state,guard,None)
    }
    // Sole-source-thread select keeps the existing probe API. Mixed
    // source threads use the guard-owning commit/registration API.
    pub fn select_ready_send(&self) -> bool { self.ready_send(&select_lock()) }
    pub fn select_ready_recv(&self) -> bool { self.ready_recv(&select_lock()) }

    /// Immediate chosen operation under the very same broker guard as
    /// readiness. If pairing with a live waiter, publish its result and
    /// claim the distinct ticket atomically.
    pub fn commit_send(&self, guard: &SelectGuard, value: T) -> SendResult<T> {
        let Some(shared)=&self.0 else { return SendResult::NotReady(value); };
        let mut state=shared.lock(guard);
        if state.closed { return SendResult::Closed(value); }
        if let Some(index)=choose_receiver(&state,guard) {
            let receiver=state.receives.remove(index).expect("live receive registration");
            receiver.slot.put(guard,ReceiveResult::Value(value));
            receiver.ticket.claim(guard,receiver.index,false);
            state.retired_receives.push_back(receiver);
            return SendResult::Sent;
        }
        if shared.capacity!=0 && state.buffered.len()<shared.capacity {
            state.buffered.push_back(value);
            return SendResult::Sent;
        }
        SendResult::NotReady(value)
    }

    pub fn commit_recv(&self, guard: &SelectGuard) -> ReceiveResult<T> {
        let Some(shared)=&self.0 else { return ReceiveResult::NotReady; };
        let mut state=shared.lock(guard);
        if let Some(value)=state.buffered.pop_front() {
            // A full buffer's oldest live sender fills this free place
            // before the broker can expose space to a later sender.
            if !state.closed {
                if let Some(index)=choose_sender(&state,guard) {
                    let sender=state.sends.remove(index).expect("live buffer sender");
                    state.buffered.push_back(sender.value);
                    sender.ticket.claim(guard,sender.index,false);
                }
            }
            return ReceiveResult::Value(value);
        }
        if let Some(index)=choose_sender(&state,guard) {
            let sender=state.sends.remove(index).expect("live send registration");
            sender.ticket.claim(guard,sender.index,false);
            return ReceiveResult::Value(sender.value);
        }
        if state.closed { return ReceiveResult::Closed; }
        ReceiveResult::NotReady
    }

    /// Used only after *all* actual operands are ready-probed under the
    /// same guard and none is ready. Own-ticket opposite cases are
    /// excluded; one select cannot pair with itself.
    pub fn register_send(&self, guard: &SelectGuard, ticket: &SelectTicket, index: usize, value: T) -> Result<(),T> {
        let Some(shared)=&self.0 else { return Err(value); };
        let mut state=shared.lock(guard);
        if !ticket.pending(guard) || send_ready(shared,&state,guard,Some(ticket)){return Err(value);}
        state.sends.push_back(PendingSend {ticket:ticket.clone(),index,value});
        Ok(())
    }
    pub fn register_recv(&self, guard: &SelectGuard, ticket: &SelectTicket, index: usize, slot: &ReceiveSlot<T>) -> bool {
        let Some(shared)=&self.0 else { return false; };
        let mut state=shared.lock(guard);
        if !ticket.pending(guard) || recv_ready(&state,guard,Some(ticket)){return false;}
        state.receives.push_back(PendingRecv {ticket:ticket.clone(),index,slot:slot.clone()});
        true
    }
    /// A chosen ticket cannot be selected again by any channel, even
    /// before physical loser removal. Cancel all registrations promptly
    /// and return all typed values/metadata for unlocked retirement.
    pub fn cancel(&self, guard: &SelectGuard, ticket: &SelectTicket) -> Cancellation<T> {
        let mut result=Cancellation::new();
        let Some(shared)=&self.0 else { return result; };
        let mut state=shared.lock(guard);
        let mut i=0;
        while i<state.sends.len(){
            if state.sends[i].ticket.same(ticket){
                result.sends.push(state.sends.remove(i).expect("cancelled send").value);
            }else{i+=1;}
        }
        let mut i=0;
        while i<state.receives.len(){
            if state.receives[i].ticket.same(ticket){
                result.receives.push(state.receives.remove(i).expect("cancelled receive"));
            }else{i+=1;}
        }
        let mut i=0;
        while i<state.retired_receives.len(){
            if state.retired_receives[i].ticket.same(ticket){
                result.receives.push(state.retired_receives.remove(i).expect("retired receive"));
            }else{i+=1;}
        }
        result
    }

    pub fn send(&self, value: T) {
        let guard=select_lock();
        match self.commit_send(&guard,value){
            SendResult::Sent => {drop(guard);}
            SendResult::Closed(value) => {drop(guard);drop(value);panic!("send on closed channel");}
            SendResult::NotReady(value) => {
                if self.is_nil(){
                    drop(guard);
                    let _keep=value;
                    loop {std::thread::park();}
                }
                let ticket=SelectTicket::new();
                if let Err(value)=self.register_send(&guard,&ticket,0,value){
                    drop(guard);drop(value);panic!("invalid waiting send registration");
                }
                drop(guard);
                let choice=ticket.wait();
                if choice.closed_send{panic!("send on closed channel");}
            }
        }
    }
    pub fn recv_with(&self, zero: impl FnOnce() -> T) -> (T,bool) {
        let guard=select_lock();
        let outcome=match self.commit_recv(&guard){
            ReceiveResult::Value(value)=>{drop(guard);ReceiveResult::Value(value)}
            ReceiveResult::Closed=>{drop(guard);ReceiveResult::Closed}
            ReceiveResult::NotReady=>{
                if self.is_nil(){drop(guard);loop{std::thread::park();}}
                let ticket=SelectTicket::new();
                let slot=ReceiveSlot::new();
                if !self.register_recv(&guard,&ticket,0,&slot){
                    drop(guard);panic!("invalid waiting receive registration");
                }
                drop(guard);
                let _choice=ticket.wait();
                let guard=select_lock();
                let retired=self.cancel(&guard,&ticket);
                drop(guard);drop(retired);
                slot.take()
            }
        };
        match outcome {
            ReceiveResult::Value(value)=>(value,true),
            ReceiveResult::Closed=>(zero(),false),
            ReceiveResult::NotReady=>unreachable!("uncommitted Go receive"),
        }
    }

    pub fn close(&self) {
        let Some(shared)=&self.0 else {panic!("close of nil channel");};
        let guard=select_lock();
        let mut state=shared.lock(&guard);
        if state.closed {drop(state);drop(guard);panic!("close of closed channel");}
        state.closed=true;
        let mut dropped=Vec::new();
        // Close can make both a send and a receive on the same waiting
        // ticket simultaneously ready. Choose among all its live cases
        // on this channel before claiming that ticket exactly once.
        loop {
            let first=state.sends.iter().find(|p| p.ticket.pending(&guard)).map(|p|p.ticket.clone())
                .or_else(||state.receives.iter().find(|p|p.ticket.pending(&guard)).map(|p|p.ticket.clone()));
            let Some(ticket)=first else {break;};
            let mut cases=Vec::new();
            for (i,p) in state.sends.iter().enumerate(){if p.ticket.same(&ticket){cases.push((true,i));}}
            for (i,p) in state.receives.iter().enumerate(){if p.ticket.same(&ticket){cases.push((false,i));}}
            let (send,index)=cases[select_uniform(cases.len())];
            if send {
                let p=state.sends.remove(index).expect("closed send registration");
                p.ticket.claim(&guard,p.index,true);
                dropped.push(p.value);
            }else{
                let p=state.receives.remove(index).expect("closed receive registration");
                // A receive registration exists only while the buffer
                // is empty (send pairs waiting receivers first).
                assert!(state.buffered.is_empty(),"waiting receive with buffered values");
                p.slot.put(&guard,ReceiveResult::Closed);
                p.ticket.claim(&guard,p.index,false);
                state.retired_receives.push_back(p);
            }
        }
        // Already-losing registrations can be removed here, too. No
        // typed value or receive slot is dropped with the broker held.
        while let Some(p)=state.sends.pop_front(){dropped.push(p.value);}
        let discarded=std::mem::take(&mut state.receives);
        drop(state);drop(guard);drop(dropped);drop(discarded);
    }

    #[cfg(test)]
    pub(crate) fn waiting_counts(&self) -> (usize,usize,usize) {
        let guard=select_lock();
        let shared=self.0.as_ref().expect("test requires channel");
        let state=shared.lock(&guard);
        let sends=state.sends.iter().filter(|p|p.ticket.pending(&guard)).count();
        let receives=state.receives.iter().filter(|p|p.ticket.pending(&guard)).count();
        if shared.capacity==0{(sends,0,receives)}else{(0,sends,receives)}
    }
}

fn select_uniform(count: usize) -> usize {
    use std::hash::{BuildHasher,Hasher};
    assert!(count!=0,"empty ready lottery");
    let count=count as u64;
    let random=std::collections::hash_map::RandomState::new();
    let threshold=count.wrapping_neg()%count;
    let mut attempt=0u64;
    loop{
        let mut hash=random.build_hasher();hash.write_u64(attempt);
        let value=hash.finish();
        if value>=threshold{return (value%count) as usize;}
        attempt=attempt.wrapping_add(1);
    }
}
pub fn select_ready_case(ready:&[bool])->i64 {
    let count=ready.iter().filter(|&&r|r).count();
    if count==0{return -1;}
    ready.iter().enumerate().filter(|(_,r)|**r).nth(select_uniform(count))
        .map(|(i,_)|i64::try_from(i).expect("select case index overflow")).expect("selected ready case")
}

impl<T:Default> Chan<T>{pub fn recv(&self)->(T,bool){self.recv_with(T::default)}}
impl<T> PartialEq for Chan<T>{fn eq(&self,other:&Self)->bool{self.same(other)}}
impl<T> Eq for Chan<T>{}
impl<T> std::hash::Hash for Chan<T>{
    fn hash<H:std::hash::Hasher>(&self,state:&mut H){
        match &self.0{
            None=>std::hash::Hash::hash(&0u8,state),
            Some(shared)=>{std::hash::Hash::hash(&1u8,state);std::hash::Hash::hash(&Arc::as_ptr(shared),state);}
        }
    }
}
