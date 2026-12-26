
// Test-only explicit auxiliary root state. It is deliberately not an
// additional public readonly.Open path, and carries the same actual lower
// provider used by the generated Tree.Has in this component.
#[cfg(test)]
pub(crate) fn open_auxiliary_component_test(path:&Path,verify:bool,authority:crate::reader::AuxiliaryRootAuthority)->Result<Database,ReaderError>{
    let opts=OpenOptions{verify_checksums:verify,require_latest:false,..OpenOptions::default()};
    Ok(Database{reader:Reader::open_auxiliary_component(path,opts,authority)?})
}
#[cfg(test)]
pub(crate) fn auxiliary_take_reads_for_test(state:&Database)->(Vec<crate::vlog_read::ReadPtr>,Vec<(crate::vlog_read::ReadPtr,[u8;32])>){
    state.reader.auxiliary_take_reads()
}
#[cfg(test)]
thread_local!{static AUXILIARY_LOWER_CALLS:std::cell::Cell<usize>=const{std::cell::Cell::new(0)};}
#[cfg(test)]
pub(crate) fn auxiliary_lower_call_count()->usize{AUXILIARY_LOWER_CALLS.with(std::cell::Cell::get)}
