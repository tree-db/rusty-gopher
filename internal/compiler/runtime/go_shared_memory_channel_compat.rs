// Only programs with actual checked channel ownership emit this
// shared structural compatibility implementation.
use crate::go_channel::Chan;
use crate::go_shared_memory::{SharedValue,structural};

impl<T:Send+'static> structural::Sealed for Chan<T>{}
impl<T:Send+'static> SharedValue for Chan<T>{
    fn go_copy(&self)->Self{self.clone()}
}
