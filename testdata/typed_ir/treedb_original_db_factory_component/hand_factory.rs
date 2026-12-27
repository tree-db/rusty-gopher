
// Independent explicit non-Go observations, not original Go declarations.
// The generated factory supplies its source-selected nil/closed policy.
pub(crate) fn observe_factory_closed(db:&Database)->bool{db.reader.observe_factory_closed()}
pub(crate) fn admit_factory_selected_class(db:&Database)->bool{db.reader.admit_factory_selected_class()}
pub(crate) fn factory_root_class_observation(db:&Database)->(u64,u16,u16){db.reader.factory_root_class_observation()}
