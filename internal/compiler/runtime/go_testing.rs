// Copyright 2015 The Go Authors. All rights reserved.
// Subtest name normalization and uniqueness follow Go 1.26.3 testing/match.go.
// The generated project must retain the Go BSD license and patent grant.
//
// Single-threaded Go test context for the generic typed IR. The harness owns
// root creation/completion; this module owns ordinary test state and synchronous
// subtests. No user callback executes with a state or name-registry borrow held.
// The Goexit path requires the separately installed C/F deferred frame hook.
// Cleanup, parallel tests, TestMain, glob filters/failfast and asynchronous
// test methods are not silently modeled here.

use std::cell::RefCell;
use std::collections::{HashMap, HashSet};
use std::rc::{Rc, Weak};

#[derive(Clone, Copy, Debug, Default, Eq, PartialEq)]
pub struct Site {
    pub symbol: u32,
    pub file: u32,
    pub offset: usize,
}

#[derive(Clone, Debug)]
pub struct LogEntry {
    pub site: Site,
    pub text: Vec<u8>,
}

#[derive(Clone, Debug)]
pub struct Report {
    pub name: Vec<u8>,
    pub failed: bool,
    pub skipped: bool,
    pub finished: bool,
    pub helpers: Vec<u32>,
    pub logs: Vec<LogEntry>,
    pub children: Vec<Report>,
}

/// Chronological test boundaries recorded by actual synchronous execution.
#[derive(Clone, Debug, Eq, PartialEq)]
pub struct TestEvent {
    pub name: Vec<u8>,
    pub action: &'static str,
}

#[derive(Default)]
struct Names {
    counts: HashMap<Vec<u8>, i32>,
    events: Vec<TestEvent>,
}

fn test_space(r: i32) -> bool {
    matches!(r, 9..=13 | 32 | 0x85 | 0xA0 | 0x1680 | 0x2000..=0x200a |
        0x2028 | 0x2029 | 0x202f | 0x205f | 0x3000)
}

fn rewrite_name(bytes: &[u8]) -> Vec<u8> {
    let mut out = Vec::new();
    let mut at = 0;
    while at < bytes.len() {
        let (r, width) = raw_rune(&bytes[at..]);
        at += width;
        if test_space(r) {
            out.push(b'_');
        } else if is_go_print(r as u32) {
            out.extend_from_slice(char::from_u32(r as u32).expect("invalid Go rune")
                .encode_utf8(&mut [0; 4]).as_bytes());
        } else {
            match r {
                7 => out.extend_from_slice(b"\\a"),
                8 => out.extend_from_slice(b"\\b"),
                0..=31 | 127 => out.extend_from_slice(format!("\\x{:02x}", r).as_bytes()),
                0..=65535 => out.extend_from_slice(format!("\\u{:04x}", r).as_bytes()),
                _ => out.extend_from_slice(format!("\\U{:08x}", r).as_bytes()),
            }
        }
    }
    out
}

// Recognize the stock #NN suffix form. The #00 form is reserved for an
// empty child name, and leading zeros are disallowed beyond two digits.
fn numbered_prefix(name: &[u8]) -> Option<(&[u8], i32)> {
    let at = name.iter().rposition(|&b| b == b'#')?;
    let prefix = &name[..at];
    let suffix = &name[at + 1..];
    if suffix.len() < 2 || (suffix.len() > 2 && suffix[0] == b'0') {
        return None;
    }
    if suffix == b"00" && !prefix.ends_with(b"/") {
        return None;
    }
    let n = std::str::from_utf8(suffix).ok()?.parse::<i32>().ok()?;
    if n < 0 {
        return None;
    }
    Some((prefix, n))
}

impl Names {
    fn unique_child(&mut self, parent: &[u8], name: &[u8]) -> Vec<u8> {
        let sub = rewrite_name(name);
        let mut base = parent.to_vec();
        base.push(b'/');
        base.extend_from_slice(&sub);
        loop {
            let count = self.counts.get(&base).copied().unwrap_or(0);
            self.counts.insert(base.clone(), count.checked_add(1).expect("Go subtest count overflow"));
            if count == 0 && !sub.is_empty() {
                if let Some((prefix, suffix)) = numbered_prefix(&base) {
                    if suffix < self.counts.get(prefix).copied().unwrap_or(0) {
                        continue;
                    }
                }
                return base;
            }
            let mut candidate = base.clone();
            candidate.extend_from_slice(format!("#{:02}", count).as_bytes());
            if self.counts.get(&candidate).copied().unwrap_or(0) == 0 {
                return candidate;
            }
        }
    }
}

#[derive(Clone, Copy, Eq, PartialEq)]
enum ExitKind {
    Failed,
    Skipped,
}

struct State {
    name: Vec<u8>,
    parent: Weak<RefCell<State>>,
    names: Rc<RefCell<Names>>,
    failed: bool,
    skipped: bool,
    finished: bool,
    exit: Option<ExitKind>,
    cleaning: bool,
    cleanups: Vec<crate::go_callable::Func<(), ()>>,
    helpers: HashSet<u32>,
    logs: Vec<LogEntry>,
    children: Vec<T>,
}

/// Canonical opaque Go *testing.T handle created only by the generic runner
/// (or its real Run operation), not by constructing the private Go struct.
#[derive(Clone, Default)]
pub struct T(Option<Rc<RefCell<State>>>);

// Only the actual synchronous owning test can legitimately perform a
// test-local Goexit. The generic C/F frame runner owns deferred invocations;
// this state identifies whether the resulting private marker is FailNow,
// SkipNow, or an unexpected bare Goexit. No Rust panic payload is converted
// to ordinary Go test success.
thread_local! {
    static ACTIVE: RefCell<Vec<Weak<RefCell<State>>>> = RefCell::new(Vec::new());
}

struct ActiveTest(Weak<RefCell<State>>);

impl ActiveTest {
    fn enter(test: &T) -> Self {
        let state = Rc::downgrade(test.state());
        ACTIVE.with(|active| active.borrow_mut().push(state.clone()));
        Self(state)
    }

    fn owns(test: &T) -> bool {
        ACTIVE.with(|active| {
            active.borrow().last().and_then(Weak::upgrade)
                .is_some_and(|state| Rc::ptr_eq(&state, test.state()))
        })
    }

    fn contains(test: &T) -> bool {
        // A synchronous child may register a cleanup with its actual
        // parent handle, not just with the current innermost test.
        ACTIVE.with(|active| {
            active.borrow().iter().filter_map(Weak::upgrade)
                .any(|state| Rc::ptr_eq(&state, test.state()))
        })
    }
}

impl Drop for ActiveTest {
    fn drop(&mut self) {
        ACTIVE.with(|active| {
            let state = active.borrow_mut().pop().expect("missing active Go test boundary");
            assert!(Weak::ptr_eq(&state, &self.0), "Go test boundary stack mismatch");
        });
    }
}

// The explicit ordinary generated test profile uses the pinned
// default Go test flags, with no Rust executable arguments. The
// compiler proves this call is reached only after initialization from
// actual Test roots. Do not act as a general command flag parser.
pub(crate) fn short_default() -> bool {
    let active = ACTIVE.with(|tests| tests.borrow().last().and_then(Weak::upgrade).is_some());
    assert!(active && std::env::args_os().len() == 1,
        "unsupported Go testing.Short outside active default unit-test profile");
    false
}

// Mark the actual cleanup phase, including when a callback adds another
// cleanup. The guard is dropped after all normal cleanup calls, or on a
// foreign unsupported unwind. No State borrow is held across user code.
struct ActiveCleanup(T);

impl ActiveCleanup {
    fn enter(test: &T) -> Self {
        {
            let mut state = test.state().borrow_mut();
            assert!(!state.finished && !state.cleaning, "Go test cleanup entered twice or after completion");
            state.cleaning = true;
        }
        Self(test.clone())
    }
}

impl Drop for ActiveCleanup {
    fn drop(&mut self) {
        self.0.state().borrow_mut().cleaning = false;
    }
}

/// One actual Go test suite has a shared matcher name registry, including
/// when an internal and external test happen to use the same root name.
/// Top-level names are not rewritten/numbered; only their subtests use the
/// shared matcher, just as Go's testing.fullName does at root level zero.
#[derive(Clone, Default)]
pub struct Suite {
    names: Rc<RefCell<Names>>,
}

impl Suite {
    pub fn root(&self, name: Vec<u8>) -> T {
        T::new_root(name, self.names.clone())
    }

    /// Return the actual observed execution sequence, not a traversal of
    /// the retained structural parent/child report tree.
    pub fn events(&self) -> Vec<TestEvent> {
        self.names.borrow().events.clone()
    }
}

impl T {
    pub fn root(name: Vec<u8>) -> Self {
        Suite::default().root(name)
    }

    fn new_root(name: Vec<u8>, names: Rc<RefCell<Names>>) -> Self {
        Self(Some(Rc::new(RefCell::new(State {
            name,
            parent: Weak::new(),
            names,
            failed: false,
            skipped: false,
            finished: false,
            exit: None,
            cleaning: false,
            cleanups: Vec::new(),
            helpers: HashSet::new(),
            logs: Vec::new(),
            children: Vec::new(),
        }))))
    }

    fn state(&self) -> &Rc<RefCell<State>> {
        self.0.as_ref().expect("nil Go *testing.T")
    }

    pub fn is_nil(&self) -> bool {
        self.0.is_none()
    }

    pub fn same(&self, other: &Self) -> bool {
        match (&self.0, &other.0) {
            (None, None) => true,
            (Some(a), Some(b)) => Rc::ptr_eq(a, b),
            _ => false,
        }
    }

    pub fn name(&self) -> Vec<u8> {
        self.state().borrow().name.clone()
    }

    pub fn failed(&self) -> bool {
        self.state().borrow().failed
    }

    pub fn skipped(&self) -> bool {
        self.state().borrow().skipped
    }

    pub fn fail(&self) {
        // Match Go's parent-first failure propagation. Use an explicit
        // ancestor list rather than recursively holding RefCell borrows.
        let mut chain = Vec::new();
        let mut node = Some(self.state().clone());
        while let Some(state) = node {
            node = state.borrow().parent.upgrade();
            chain.push(state);
        }
        for state in chain.into_iter().rev() {
            let mut state = state.borrow_mut();
            assert!(!state.finished, "Go testing.T.Fail after test completion");
            state.failed = true;
        }
    }

    /// Store the calling typed function identity. A later test reporter can
    /// use these marks together with actual source-stack metadata for Go's
    /// helper file/line attribution. No exact stack formatting is claimed here.
    pub fn helper(&self, site: Site) {
        self.state().borrow_mut().helpers.insert(site.symbol);
    }

    /// D's typed formatter supplies actual Go-formatted bytes before this
    /// call. Preserve them; do not reinterpret Go strings as Rust lossy text.
    pub fn log(&self, mut text: Vec<u8>, site: Site) {
        if !text.ends_with(b"\n") {
            text.push(b'\n');
        }
        // A completed child can still write to its closest active ancestor,
        // as Go's common.destination does. Do not hold a child borrow while
        // walking or mutating the parent's state.
        let mut node = self.state().clone();
        loop {
            let parent = {
                let mut state = node.borrow_mut();
                if !state.finished {
                    state.logs.push(LogEntry { site, text });
                    return;
                }
                state.parent.upgrade()
            };
            node = parent.expect("Go testing.T.Log after test and all parents completed");
        }
    }

    pub fn error(&self, text: Vec<u8>, site: Site) {
        self.log(text, site);
        self.fail();
    }

    fn child(&self, name: &[u8]) -> Self {
        let parent = self.state();
        let (parent_name, names) = {
            let state = parent.borrow();
            assert!(!state.finished, "Go testing.T.Run after test completion");
            assert!(!state.cleaning, "unsupported Go testing.T.Run during Cleanup");
            (state.name.clone(), state.names.clone())
        };
        let child_name = names.borrow_mut().unique_child(&parent_name, name);
        let child = Self(Some(Rc::new(RefCell::new(State {
            name: child_name,
            parent: Rc::downgrade(parent),
            names,
            failed: false,
            skipped: false,
            finished: false,
            exit: None,
            cleaning: false,
            cleanups: Vec::new(),
            helpers: HashSet::new(),
            logs: Vec::new(),
            children: Vec::new(),
        }))));
        parent.borrow_mut().children.push(child.clone());
        child
    }

    fn record_event(&self, action: &'static str) {
        let (name, shared) = {
            let state = self.state().borrow();
            (state.name.clone(), state.names.clone())
        };
        shared.borrow_mut().events.push(TestEvent { name, action });
    }

    /// The generated sequential root harness and Run both use the actual
    /// owning test boundary. All generated Go frames must have the common
    /// deferred-invocation hook before this control path is installed.
    pub fn execute(&self, callback: impl FnOnce(T)) -> bool {
        let active = ActiveTest::enter(self);
        self.record_event("run");
        let outcome = crate::typed_ir_goexit::catch_test(|| callback(self.clone()));
        self.settle_control(outcome);
        // Body function defers have already run when catch_test
        // returns. In this synchronous harness every actual child Run
        // is also complete. Keep the owning test active until all its
        // separately registered cleanups have executed and logged.
        self.run_cleanups();
        drop(active);
        let passed = self.finish();
        self.record_event(if !passed { "fail" } else if self.skipped() { "skip" } else { "pass" });
        passed
    }

    // A body or a cleanup callback is one actual owning synchronous
    // invocation. Consume its own test-local exit receipt before the
    // next cleanup; existing failed/skipped state is never cleared.
    fn settle_control(&self, outcome: crate::typed_ir_goexit::TestExit<()>) {
        let requested_exit = self.state().borrow_mut().exit.take();
        match outcome {
            crate::typed_ir_goexit::TestExit::Returned(()) => {
                if requested_exit.is_some() {
                    self.error(b"Go test returned after a nonreturning exit".to_vec(), Site::default());
                }
            }
            crate::typed_ir_goexit::TestExit::Exited => {
                if requested_exit.is_none() {
                    // A bare runtime.Goexit is not a passing Go test.
                    self.error(b"Go test called Goexit without FailNow or SkipNow".to_vec(), Site::default());
                }
            }
        }
    }

    // The compiler passes the already sampled Go func() value. Its
    // shared captures remain live, but later reassignments of the
    // variable used at the registration site cannot change this value.
    pub fn cleanup(&self, callback: crate::go_callable::Func<(), ()>) {
        assert!(ActiveTest::contains(self), "unsupported Cleanup on a test outside the actual active stack");
        let mut state = self.state().borrow_mut();
        assert!(!state.finished, "unsupported Go testing.Cleanup after test completion");
        state.cleanups.push(callback);
    }

    fn run_cleanups(&self) {
        let _cleaning = ActiveCleanup::enter(self);
        loop {
            // Remove exactly one action before invoking it. A callback
            // can register additional actions (including with its parent
            // handle) without borrowing the State during user code.
            let next = { self.state().borrow_mut().cleanups.pop() };
            let Some(callback) = next else { break; };
            // Nil-function panic/recover is not a qualified Go runtime
            // behavior. Keep an explicit unsupported failure at the
            // actual invocation, never silently drop a nil callback.
            assert!(!callback.is_nil(), "unsupported nil Go testing.Cleanup callback");
            let outcome = crate::typed_ir_goexit::catch_test(|| {
                callback.call_or((), crate::go_callable::nil_call)
            });
            // Only the existing private Goexit is caught. Foreign
            // backend/implicit panic behavior remains unsupported and
            // is never converted into a passing test or a fake report.
            self.settle_control(outcome);
        }
    }

    fn exit(&self, kind: ExitKind) -> ! {
        assert!(ActiveTest::owns(self), "Go testing.T nonreturning method on a different active test");
        if kind == ExitKind::Failed {
            self.fail();
        }
        {
            let mut state = self.state().borrow_mut();
            state.exit = Some(kind);
            if kind == ExitKind::Skipped {
                state.skipped = true;
            }
        }
        // Do not mark finished here: actual function frames must still run
        // their deferred calls, which may log, fail, or modify named results.
        crate::typed_ir_goexit::goexit()
    }

    pub fn fail_now(&self) {
        self.exit(ExitKind::Failed);
    }

    pub fn skip_now(&self) {
        self.exit(ExitKind::Skipped);
    }

    pub fn fatal(&self, text: Vec<u8>, site: Site) {
        self.log(text, site);
        self.fail_now();
    }

    pub fn skip(&self, text: Vec<u8>, site: Site) {
        self.log(text, site);
        self.skip_now();
    }

    /// Synchronous complete subtest with actual callback and shared state;
    /// only the private test-local Goexit transport is caught at its boundary.
    pub fn run(&self, name: &[u8], callback: impl FnOnce(T)) -> bool {
        self.child(name).execute(callback)
    }

    pub fn finish(&self) -> bool {
        let mut state = self.state().borrow_mut();
        assert!(!state.finished, "Go test completed twice");
        assert!(!state.cleaning && state.cleanups.is_empty(), "Go test finished before actual cleanup completion");
        state.finished = true;
        !state.failed
    }

    /// Structured state for the generic sequential harness. The report's
    /// raw bytes/status are not a claim of byte-identical Go test decoration,
    /// timing, helper stack locations or verbosity formatting.
    pub fn report(&self) -> Report {
        let (name, failed, skipped, finished, mut helpers, logs, children) = {
            let state = self.state().borrow();
            (
                state.name.clone(),
                state.failed,
                state.skipped,
                state.finished,
                state.helpers.iter().copied().collect::<Vec<_>>(),
                state.logs.clone(),
                state.children.clone(),
            )
        };
        helpers.sort_unstable();
        Report {
            name,
            failed,
            skipped,
            finished,
            helpers,
            logs,
            children: children.iter().map(T::report).collect(),
        }
    }
}

impl PartialEq for T {
    fn eq(&self, other: &Self) -> bool {
        self.same(other)
    }
}
impl Eq for T {}
