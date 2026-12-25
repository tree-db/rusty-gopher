// Checked whole-entered ordinary shared pointer support: these structural
// carrier impls are emitted only with the actual prepared program proof.
use crate::go_shared_memory::{SharedPlace,SharedValue,structural};
use crate::go_memory::Array;
use crate::go_channel::Chan;

impl structural::Sealed for Vec<u8>{}
impl SharedValue for Vec<u8>{
    fn go_copy(&self)->Self{self.clone()}
}
impl<T:Send+'static> structural::Sealed for Chan<T>{}
impl<T:Send+'static> SharedValue for Chan<T>{
    fn go_copy(&self)->Self{self.clone()}
}
impl<T:SharedValue,const N:usize> structural::Sealed for Array<T,N>{}
impl<T:SharedValue,const N:usize> SharedValue for Array<T,N>{
    fn go_copy(&self)->Self{Self(self.0.go_copy())}
}
impl<T:SharedValue,const N:usize> SharedPlace<Array<T,N>>{
    pub(crate) fn array_index_place(&self,index:i64)->SharedPlace<T>{
        match usize::try_from(index){
            Ok(i) if i<N=>self.element(i,|a,i|&a.0[i],|a,i|&mut a.0[i]),
            _=>SharedPlace::invalid("Go array index out of range"),
        }
    }
}
