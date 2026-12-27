
// Bounded private factory-class receipt from the exact same selected index
// page bytes used to authenticate and decode the retained child separators.
// This does not admit arbitrary root classes or an alternate iterator.
pub(crate) struct CheckedFactoryRootClass { user:u64, flags:u16 }
impl CheckedFactoryRootClass {
    pub(crate) fn selected_internal(&self)->bool {
        self.user!=0 && self.flags==0x9083 && (self.flags & 0x003f)==0x0003
    }
    pub(crate) fn observation(&self)->(u64,u16,u16) {
        (self.user,self.flags,self.flags&0x003f)
    }
}
pub(crate) fn decode_factory_children(index:&[u8],root:Selected,key_budget:usize)->R<(Vec<Child>,CheckedFactoryRootClass)> {
    let selected=page(index,root.user)?;
    let receipt=CheckedFactoryRootClass{user:root.user,flags:u16at(selected,12)};
    if !receipt.selected_internal(){return Err(RootFault::UnsupportedLayout);}
    let children=decode_children(index,root,key_budget)?;
    Ok((children,receipt))
}
