//! Independent handwritten witness of exact generic visible-byte inputs;
//! only runtime leaf semantics, not compiler input ABI authorization.
mod go_memory;
mod go_native_local_resource;
mod go_native_readonly_snapshot;
mod go_native_visible_byte_input;

use crate::go_memory::Slice;
use crate::go_native_readonly_snapshot::LocalResourceOutcome;
use crate::go_native_visible_byte_input::{CapturedVisibleBytes,with_visible_readonly_bytes};

fn show(tag:&str,v:Option<&[u8]>)->LocalResourceOutcome<(),()>{
    let n=v.map_or(0,<[u8]>::len);
    let sum:u64=v.map_or(0,|b|b.iter().map(|x|u64::from(*x)).sum());
    eprintln!("{tag} {} {n} {sum}",v.is_none());
    LocalResourceOutcome::Success(())
}
fn sample(tag:&str,v:&Slice<u8>){
    assert!(matches!(with_visible_readonly_bytes(v,8,|b|show(tag,b)),LocalResourceOutcome::Success(())));
}
fn observe(tag:&str,v:&CapturedVisibleBytes){
    assert!(matches!(v.with_current(8,|b|show(tag,b)),LocalResourceOutcome::Success(())));
}
fn main(){
    let nil_bytes:Slice<u8>=Slice::default();
    let empty=Slice::<u8>::make(0,4);
    sample("nil",&nil_bytes);
    sample("empty",&empty);
    let base=Slice::literal(vec![9u8,10,11,12,13]);
    let mut window=base.view(Some(1),Some(3),Some(4));
    let b=CapturedVisibleBytes::capture(&window,8).unwrap();
    let frozen=b.freeze_checked(8).unwrap();
    observe("captured",&b);
    base.set(1,77);
    window=window.view(Some(1),Some(2),None);
    sample("rebound",&window);
    observe("live-alias",&b);
    base.set(2,99);
    observe("later-alias",&b);
    assert!(matches!(show("frozen",frozen.as_option()),LocalResourceOutcome::Success(())));
    observe("captured-nil",&CapturedVisibleBytes::capture(&nil_bytes,8).unwrap());
    observe("captured-empty",&CapturedVisibleBytes::capture(&empty,8).unwrap());
}
