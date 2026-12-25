// Finite checked ordinary shared empty interface carrier only.
// No arbitrary opaque or method table, no unsafe Send/Sync, no
// local Rc interface replacement outside the selected compiler plan.
#![allow(dead_code)]
use std::any::Any;
use std::sync::Arc;
use crate::go_shared_memory::{SharedValue,structural};

struct Dynamic {
    tag: u32, // actual checked Go nominal type identity, NOT Rust TypeId
    value: Box<dyn Any + Send + Sync>,
}

#[derive(Clone,Default)]
pub struct SharedInterface(Option<Arc<Dynamic>>);
impl SharedInterface {
    pub fn nil()->Self{Self(None)}
    pub fn is_nil(&self)->bool{self.0.is_none()}
    pub fn boxed<T:SharedValue+Sync>(tag:u32,value:T)->Self{
        assert!(tag!=0,"missing checked shared interface dynamic type");
        Self(Some(Arc::new(Dynamic{tag,value:Box::new(value)})))
    }
    pub fn assert_concrete<T:SharedValue+Sync>(&self, tag:u32)->Option<T>{
        let dynamic=self.0.as_ref()?;
        if dynamic.tag!=tag{return None}
        // A matching checked Go descriptor always has the same
        // concrete physical Rust type. Never infer the descriptor from
        // the Rust downcast; named Go integer aliases can share it.
        let value=dynamic.value.downcast_ref::<T>().expect("different actual shared interface descriptor representation");
        Some(value.go_copy())
    }
}
impl structural::Sealed for SharedInterface{}
impl SharedValue for SharedInterface{
    fn go_copy(&self)->Self{self.clone()}
}
