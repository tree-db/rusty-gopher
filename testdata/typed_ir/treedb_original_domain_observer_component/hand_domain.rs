
// Source-bound receipt is independently supplied by the checked exact fresh
// input caller, before the native oracle. It is not an allocator receipt.
pub(crate) struct RetainedBoundInputReceipt {
    start:Option<(Vec<u8>,usize)>,end:Option<(Vec<u8>,usize)>,
}
pub(crate) fn exact_fresh_bound_input_receipt(start:Option<(&[u8],usize)>,end:Option<(&[u8],usize)>)->Outcome<RetainedBoundInputReceipt,RootRole>{
    fn capture(v:Option<(&[u8],usize)>)->Option<Option<(Vec<u8>,usize)>>{
        match v{
            None=>Some(None),
            Some((bytes,cap)) if cap==bytes.len()&&cap<=65536=>Some(Some((bytes.to_vec(),cap))),
            _=>None,
        }
    }
    match (capture(start),capture(end)){
        (Some(start),Some(end))=>Outcome::Success(RetainedBoundInputReceipt{start,end}),
        _=>Outcome::Unsupported(LocalResourceOperationFault::Unsupported("unqualified fresh source bound receipt")),
    }
}
pub(crate) fn observe_retained_bounds(_:&Database,c:&Cursor,source:&RetainedBoundInputReceipt)->Outcome<(Option<(Vec<u8>,usize)>,Option<(Vec<u8>,usize)>),RootRole>{
    fn bind(actual:Option<Vec<u8>>,source:&Option<(Vec<u8>,usize)>)->Option<Option<(Vec<u8>,usize)>>{
        match (actual,source){
            (None,None)=>Some(None),
            (Some(actual),Some((bytes,cap))) if actual.as_slice()==bytes.as_slice()&&*cap==actual.len()=>Some(Some((actual,*cap))),
            _=>None,
        }
    }
    match cursor_result(c.core.observe_retained_domain_bytes()){
        Outcome::Success((start,end))=>match (bind(start,&source.start),bind(end,&source.end)){
            (Some(start),Some(end))=>Outcome::Success((start,end)),
            _=>Outcome::Unsupported(LocalResourceOperationFault::Unsupported("different same-live retained source bound receipt")),
        },
        Outcome::SourceError(role)=>Outcome::SourceError(role),
        Outcome::Unsupported(fault)=>Outcome::Unsupported(fault),
    }
}
