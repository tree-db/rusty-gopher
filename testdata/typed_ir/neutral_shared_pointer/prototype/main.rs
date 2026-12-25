#[path = "../../../../internal/compiler/runtime/go_shared_memory.rs"]
mod go_shared_memory;
#[path = "../../../../internal/compiler/runtime/go_channel_generic.rs"]
mod go_channel;

use go_shared_memory::{SharedPlace, SharedPtr, SharedValue, structural};
use go_channel::Chan;

struct Inner { a: [i64;3] }
impl structural::Sealed for Inner {}
impl SharedValue for Inner { fn go_copy(&self)->Self { Self{a:self.a.go_copy()} } }
struct Record { n:i64, inner:Inner }
impl structural::Sealed for Record {}
impl SharedValue for Record { fn go_copy(&self)->Self { Self{n:self.n,inner:self.inner.go_copy()} } }
struct Envelope { link:SharedPtr<i64>, count:i64 }
impl structural::Sealed for Envelope {}
impl SharedValue for Envelope { fn go_copy(&self)->Self { Self{link:self.link.go_copy(),count:self.count} } }

fn record(n:i64,a:[i64;3])->Record { Record{n,inner:Inner{a}} }
fn n(root:&SharedPlace<Record>)->SharedPlace<i64>{root.field(0,|r|&r.n,|r|&mut r.n)}
fn array(root:&SharedPlace<Record>,i:i64)->SharedPlace<i64>{root.field(1,|r|&r.inner,|r|&mut r.inner).field(0,|r|&r.a,|r|&mut r.a).index_place(i)}

fn main(){
 let root=SharedPlace::new(record(1,[2,3,4]));
 let p=root.address(); let alias=p.clone(); let a=n(&root).address(); let b=array(&root,1).address();
 eprintln!("{} {} {} {} {}",p==alias,a==n(&p.deref_place()).address(),b==array(&p.deref_place(),1).address(),b!=array(&p.deref_place(),2).address(),p!=SharedPtr::new(record(0,[0;3])));
 let input=Chan::<SharedPtr<Record>>::make(0); let ack=Chan::<SharedPtr<Record>>::make(0);
 let from=input.clone();let to=ack.clone();
 let worker=std::thread::spawn(move||{let(q,ok)=from.recv();assert!(ok);n(&q.deref_place()).store(21);array(&q.deref_place(),2).store(43);to.send(q);});
 input.send(p.clone());let(returned,ok)=ack.recv();assert!(ok);worker.join().unwrap();
 eprintln!("{} {} {} {}",returned==p,root.load().n,root.load().inner.a[2],a.deref_place().load());
 root.store(record(9,[10,11,12]));
 eprintln!("{} {} {}",a.deref_place().load(),b.deref_place().load(),b==array(&root,1).address());
 b.deref_place().store(77);eprintln!("{}",root.load().inner.a[1]);
 let projected=Chan::<SharedPtr<i64>>::make(0);let done=Chan::<bool>::make(0);
 let from=projected.clone();let to=done.clone();
 let worker=std::thread::spawn(move||{let(q,ok)=from.recv();assert!(ok);q.deref_place().store(65);to.send(true);});
 projected.send(a.clone());assert!(done.recv().0);worker.join().unwrap();eprintln!("{} {}",root.load().n,a.deref_place().load());
 let snapshot=root.load();n(&root).store(72);eprintln!("{} {}",snapshot.n,root.load().n);
 let env=SharedPlace::new(Envelope{link:a.clone(),count:7});let copy=env.load();
 env.field(1,|e|&e.count,|e|&mut e.count).store(9);copy.link.deref_place().store(73);
 eprintln!("{} {} {} {}",copy.count,env.load().count,copy.link==env.load().link,root.load().n);
 env.field(0,|e|&e.link,|e|&mut e.link).store(SharedPtr::new(0));eprintln!("{} {}",copy.link!=env.load().link,copy.link.deref_place().load());
 let nilp=SharedPtr::<Record>::default();eprintln!("{} {} {}",nilp.is_nil(),nilp==nilp.clone(),nilp!=p);
}
