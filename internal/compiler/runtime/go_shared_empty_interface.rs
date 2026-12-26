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
    // These helpers are emitted only by a checked, finite comparison site.
    // Use the checked Go tag before inspecting Rust representation. Distinct
    // named Go types may share the same Rust representation.
    pub fn tag(&self)->Option<u32>{self.0.as_ref().map(|v|v.tag)}
    pub fn equal_concrete<T:SharedValue+Sync>(&self,other:&Self,tag:u32,equal:impl FnOnce(&T,&T)->bool)->bool {
        let a=self.0.as_ref().expect("proved nonnil left header");
        let b=other.0.as_ref().expect("proved nonnil right header");
        assert!(a.tag==tag && b.tag==tag,"different proved Go equality tag");
        equal(a.value.downcast_ref::<T>().expect("wrong left equality representation"),
              b.value.downcast_ref::<T>().expect("wrong right equality representation"))
    }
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
