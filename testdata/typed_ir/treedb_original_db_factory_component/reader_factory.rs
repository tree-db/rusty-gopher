
impl Reader {
    pub(crate) fn observe_factory_closed(&self)->bool{self.closed}
    pub(crate) fn admit_factory_selected_class(&self)->bool{
        !self.closed && self.factory_root_class.selected_internal()
    }
    pub(crate) fn factory_root_class_observation(&self)->(u64,u16,u16){
        self.factory_root_class.observation()
    }
}
