
// A fixed CPU submission is not a generic channel operation. The proof
// ensures one coordinator, a fully drained prior phase, contiguous private
// job IDs, enough capacity, and a pure indexed result. Make the whole phase
// visible before notifying sleepers; a later receiver will see the same
// queued IDs under the mutex even if it was not waiting at notification.
impl Queue<usize> {
    pub(crate) fn enqueue_fixed_cpu_range(&self, first: usize, count: usize) {
        let mut state = self.state.lock().expect("queue lock");
        assert!(!state.closed && state.pending.is_empty() && count > 1 && count <= self.cap);
        let end = first.checked_add(count).expect("proved bounded job IDs");
        state.pending.extend(first..end);
        drop(state);
        self.ready.notify_all();
    }
}
