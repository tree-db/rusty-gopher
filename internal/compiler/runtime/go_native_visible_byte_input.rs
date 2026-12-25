//! Generic explicitly checked byte-slice input bridge candidate.
//! No Go source/ABI admission: a generated source contract must authorize
//! the operation's readonly/non-escaping use, no callback or concurrency,
//! and any retained alias/lifetime policy. A Go slice is a descriptor,
//! not a Rust borrowed slice; nil and nonnil-empty remain distinct.
//! This asset does not grant arbitrary snapshot equivalence.

#![forbid(unsafe_code)]
use crate::go_memory::Slice;
use crate::go_native_readonly_snapshot::{LocalResourceOperationFault,LocalResourceOutcome};

/// One exact visible byte window, not the underlying capacity. Never
/// expose bytes outside Go's current length or silently coerce nil to empty.
pub(crate) enum VisibleBytes{
    Nil,
    NonNil(Vec<u8>),
}
impl VisibleBytes{
    pub(crate) fn as_option(&self)->Option<&[u8]>{
        match self{Self::Nil=>None,Self::NonNil(values)=>Some(values)}
    }
}

fn copy_visible(input:&Slice<u8>,max:usize)->Result<VisibleBytes,LocalResourceOperationFault>{
    let n=usize::try_from(input.len()).map_err(|_|LocalResourceOperationFault::Unsupported("byte input extent"))?;
    if n>max{return Err(LocalResourceOperationFault::Unsupported("byte input budget"));}
    if input.is_nil(){
        if n!=0{return Err(LocalResourceOperationFault::Unsupported("nil byte input extent"));}
        return Ok(VisibleBytes::Nil);
    }
    let mut values=Vec::new();
    values.try_reserve_exact(n).map_err(|_|LocalResourceOperationFault::Unsupported("byte input allocation"))?;
    for i in 0..input.len(){values.push(input.get(i));}
    Ok(VisibleBytes::NonNil(values))
}

/// The hand operation receives an ephemeral view of exactly one current
/// readonly input value; the checked boundary must prove no input mutation,
/// identity observation or state/callback/concurrent use that invalidates
/// snapshot equivalence. The caller's Go Slice is never reconstructed.
pub(crate) fn with_visible_readonly_bytes<T,R>(
    input:&Slice<u8>,max:usize,
    invoke:impl for<'a> FnOnce(Option<&'a [u8]>)->LocalResourceOutcome<T,R>,
)->LocalResourceOutcome<T,R>{
    match copy_visible(input,max){
        Ok(values)=>invoke(values.as_option()),
        Err(fault)=>LocalResourceOutcome::Unsupported(fault),
    }
}

/// Explicit captured Go descriptor for a derived state when original source
/// retains a byte-slice input. This does not freeze its backing. Rechecking
/// visible bytes at a later operation observes backed modifications while
/// descriptor offset/len remain those at capture, as with a Go slice copy.
/// The generated owner/source contract still determines when sampling
/// occurs; this asset does not grant arbitrary mutable-reference semantics.
pub(crate) struct CapturedVisibleBytes{descriptor:Slice<u8>}
impl CapturedVisibleBytes{
    pub(crate) fn capture(input:&Slice<u8>,max:usize)->Result<Self,LocalResourceOperationFault>{
        let n=usize::try_from(input.len()).map_err(|_|LocalResourceOperationFault::Unsupported("byte input extent"))?;
        if n>max{return Err(LocalResourceOperationFault::Unsupported("byte input budget"));}
        Ok(Self{descriptor:input.clone()})
    }
    pub(crate) fn with_current<T,R>(&self,max:usize,
        invoke:impl for<'a> FnOnce(Option<&'a [u8]>)->LocalResourceOutcome<T,R>,
    )->LocalResourceOutcome<T,R>{
        with_visible_readonly_bytes(&self.descriptor,max,invoke)
    }
    /// An intentionally frozen bound, only after the source/caller proof
    /// establishes no visible mutation for the entire retained lifetime.
    pub(crate) fn freeze_checked(&self,max:usize)->Result<VisibleBytes,LocalResourceOperationFault>{
        copy_visible(&self.descriptor,max)
    }
}

#[cfg(test)]
mod tests{
    use super::*;
    fn snapshot(x:&Slice<u8>,max:usize)->LocalResourceOutcome<Option<Vec<u8>>,()>{
        with_visible_readonly_bytes(x,max,|x|LocalResourceOutcome::Success(x.map(<[u8]>::to_vec)))
    }
    #[test]
    fn nil_empty_visible_window_budget(){
        let nil=Slice::default();let empty=Slice::<u8>::make(0,4);
        assert!(matches!(snapshot(&nil,0),LocalResourceOutcome::Success(None)));
        assert!(matches!(snapshot(&empty,0),LocalResourceOutcome::Success(Some(v)) if v.is_empty()));
        let base=Slice::literal(vec![9,10,11,12]);
        let window=base.view(Some(1),Some(3),None);
        assert!(matches!(snapshot(&window,2),LocalResourceOutcome::Success(Some(v)) if v==[10,11]));
        assert!(matches!(snapshot(&window,1),LocalResourceOutcome::Unsupported(LocalResourceOperationFault::Unsupported("byte input budget"))));
        assert!(matches!(CapturedVisibleBytes::capture(&window,1),Err(LocalResourceOperationFault::Unsupported("byte input budget"))));
    }
    #[test]
    fn captured_descriptor_live_alias_and_checked_freeze_are_distinct(){
        let base=Slice::literal(vec![9,10,11,12]);
        let mut current=base.view(Some(1),Some(3),None);
        let captured=CapturedVisibleBytes::capture(&current,2).unwrap();
        let frozen=captured.freeze_checked(2).unwrap();
        base.set(1,77);
        current=current.view(Some(1),Some(2),None);
        assert!(matches!(snapshot(&current,1),LocalResourceOutcome::Success(Some(v)) if v==[11]));
        assert!(matches!(captured.with_current(2,|x|LocalResourceOutcome::<_,()>::Success(x.map(<[u8]>::to_vec))),
            LocalResourceOutcome::Success(Some(v)) if v==[77,11]));
        assert_eq!(frozen.as_option(),Some([10u8,11].as_slice()));
        assert!(matches!(captured.with_current(1,|_|LocalResourceOutcome::<(),()>::Success(())),
            LocalResourceOutcome::Unsupported(LocalResourceOperationFault::Unsupported("byte input budget"))));
    }
}
