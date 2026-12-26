
// This separately qualified test-only entry binds a physically observed
// auxiliary root, never relabels Selected.user or grants public Open.
#[cfg(test)]
pub(crate) fn decode_bound_auxiliary_children(index:&[u8],selected:Selected,auxiliary:u64,key_budget:usize)->R<Vec<Child>>{
    req(auxiliary>=2&&auxiliary<selected.proof.total&&auxiliary!=selected.user&&auxiliary!=selected.system)?;
    decode_children_from_page(index,auxiliary,key_budget)
}
