//! Real sequential private stock crc32 roots and portable update state.
//! Source contract: Go1.26.3 src/hash/crc32/crc32.go and crc32_generic.go.
//! Go source Copyright 2009, 2011 The Go Authors; BSD-style license.
//! Future selected emission must retain the actual shared LICENSE-Go.
//! The selected source, complete dependency initialization and actual
//! readonly table/caller/observer receipts must independently authorize
//! every emitted operation. No general sync.OnceFunc, hardware/CPU,
//! mutable canonical Table, panic/recovery or concurrent behavior is
//! granted by this isolated source kernel.

use std::cell::{Cell, RefCell};
use crate::go_memory::{Array, Ptr, Slice};

pub(crate) type Table = Array<u32, 256>;
type Slicing8 = Array<Table, 8>;

const IEEE: u32 = 0xedb88320;
const CASTAGNOLI: u32 = 0x82f63b78;

// Actual stock simplePopulateTable recurrence.
fn populate(poly: u32) -> Table {
    let mut table = Table::default();
    for i in 0..256 {
        let mut crc = i as u32;
        for _ in 0..8 {
            crc = if crc & 1 == 1 { (crc >> 1) ^ poly } else { crc >> 1 };
        }
        table.0[i] = crc;
    }
    table
}

fn make_table(poly: u32) -> Ptr<Table> {
    // Fresh actual pointer root on each non-cached constructor.
    Ptr::new(populate(poly))
}

fn make_slicing8(poly: u32) -> Ptr<Slicing8> {
    let mut table = Slicing8::default();
    table.0[0] = populate(poly);
    for i in 0..256 {
        let mut crc = table.0[0].0[i];
        for j in 1..8 {
            crc = table.0[0].0[(crc & 0xff) as usize] ^ (crc >> 8);
            table.0[j].0[i] = crc;
        }
    }
    Ptr::new(table)
}

// The ordinary unknown-but-readonly *Table branch reads its actual
// live elements, never substitutes by polynomial or by table contents.
fn simple_update(mut crc: u32, table: &Ptr<Table>, data: &Slice<u8>) -> u32 {
    crc = !crc;
    for i in 0..data.len() {
        let ix = ((crc as u8) ^ data.get(i)) as i64;
        crc = Table::index_place(&table.deref_place(), ix).load() ^ (crc >> 8);
    }
    !crc
}

// Exact selected portable slicing-by-8 update recurrence. The private
// table is never exposed or mutated once prepared; this snapshot is
// only of that private immutable table, not the public Table pointer.
fn slicing_update(mut crc: u32, table: &Ptr<Slicing8>, data: &Slice<u8>) -> u32 {
    let table = table.deref_place().load();
    let mut offset = 0;
    let len = data.len();
    if len >= 16 {
        crc = !crc;
        while len - offset > 8 {
            crc ^= u32::from_le_bytes([
                data.get(offset), data.get(offset+1), data.get(offset+2), data.get(offset+3),
            ]);
            crc = table.0[0].0[data.get(offset+7) as usize]
                ^ table.0[1].0[data.get(offset+6) as usize]
                ^ table.0[2].0[data.get(offset+5) as usize]
                ^ table.0[3].0[data.get(offset+4) as usize]
                ^ table.0[4].0[(crc >> 24) as usize]
                ^ table.0[5].0[((crc >> 16) & 0xff) as usize]
                ^ table.0[6].0[((crc >> 8) & 0xff) as usize]
                ^ table.0[7].0[(crc & 0xff) as usize];
            offset += 8;
        }
        crc = !crc;
    }
    if offset == len { return crc; }
    crc = !crc;
    for i in offset..len {
        crc = table.0[0].0[((crc as u8) ^ data.get(i)) as usize] ^ (crc >> 8);
    }
    !crc
}

// Real state of ONLY the two original closed, deterministic, ordinary
// nonpanic private callbacks. Not a user-facing sync.Once adapter:
// unsupported reentry/panic/concurrent observations are not simulated.
#[derive(Copy, Clone, Debug, PartialEq, Eq)]
enum OnceState { Unconstructed, Ready, Running, Done }

struct PrivateOnce(Cell<OnceState>);
impl PrivateOnce {
    const fn empty() -> Self { Self(Cell::new(OnceState::Unconstructed)) }
    fn construct(&self) {
        assert_eq!(self.0.get(), OnceState::Unconstructed, "duplicate CRC once closure root");
        self.0.set(OnceState::Ready);
    }
    fn run(&self, callback: impl FnOnce()) {
        match self.0.get() {
            OnceState::Done => return,
            OnceState::Ready => self.0.set(OnceState::Running),
            _ => panic!("CRC private once used outside proved ordinary initialized lifecycle"),
        }
        // No owner RefCell borrow survives the actual callback.
        callback();
        self.0.set(OnceState::Done);
    }
}

pub(crate) struct Crc32Roots {
    ieee_table: RefCell<Option<Ptr<Table>>>,
    castagnoli_table: RefCell<Option<Ptr<Table>>>,
    ieee_update: RefCell<Option<Ptr<Slicing8>>>,
    castagnoli_update: RefCell<Option<Ptr<Slicing8>>>,
    have_castagnoli: Cell<bool>,
    ieee_once: PrivateOnce,
    castagnoli_once: PrivateOnce,
}

impl Crc32Roots {
    pub(crate) const fn empty() -> Self {
        Self {
            ieee_table: RefCell::new(None),
            castagnoli_table: RefCell::new(None),
            ieee_update: RefCell::new(None),
            castagnoli_update: RefCell::new(None),
            have_castagnoli: Cell::new(false),
            ieee_once: PrivateOnce::empty(),
            castagnoli_once: PrivateOnce::empty(),
        }
    }

    // Three distinct real original InitOrder actions. The complete
    // checked source startup transaction, not a first observation,
    // executes these at their actual source ordinals.
    pub(crate) fn initialize_ieee_table(&self) {
        assert!(self.ieee_table.borrow().is_none(), "duplicate eager IEEETable root");
        *self.ieee_table.borrow_mut() = Some(make_table(IEEE));
    }
    pub(crate) fn initialize_ieee_once(&self) { self.ieee_once.construct(); }
    pub(crate) fn initialize_castagnoli_once(&self) { self.castagnoli_once.construct(); }

    pub(crate) fn ieee_table(&self) -> Ptr<Table> {
        self.ieee_table.borrow().as_ref().expect("eager IEEETable not initialized").clone()
    }

    fn ensure_ieee(&self) {
        // Eager public Table allocated only at its original init;
        // the actual private software update state is lazy.
        self.ieee_once.run(|| {
            let private = make_slicing8(IEEE);
            *self.ieee_update.borrow_mut() = Some(private);
        });
    }
    fn ensure_castagnoli(&self) {
        self.castagnoli_once.run(|| {
            let public = make_table(CASTAGNOLI);
            *self.castagnoli_table.borrow_mut() = Some(public);
            let private = make_slicing8(CASTAGNOLI);
            *self.castagnoli_update.borrow_mut() = Some(private);
            // Original sequential atomic flag's ordering: publish
            // only after both table and update state are ready.
            self.have_castagnoli.set(true);
        });
    }

    pub(crate) fn make_table(&self, poly: u32) -> Ptr<Table> {
        match poly {
            IEEE => { self.ensure_ieee(); self.ieee_table() }
            CASTAGNOLI => {
                self.ensure_castagnoli();
                self.castagnoli_table.borrow().as_ref().expect("missing real Castagnoli root").clone()
            }
            _ => make_table(poly),
        }
    }

    pub(crate) fn update(&self, crc: u32, table: Ptr<Table>, data: Slice<u8>) -> u32 {
        // Actual source branches depend on the real Ptr identity,
        // not equal table contents or an inferred polynomial enum.
        if self.have_castagnoli.get() {
            let canonical = self.castagnoli_table.borrow().as_ref().expect("missing real Castagnoli root").clone();
            if table.same(&canonical) {
                let private = self.castagnoli_update.borrow().as_ref().expect("missing private Castagnoli update state").clone();
                return slicing_update(crc, &private, &data);
            }
        }
        if table.same(&self.ieee_table()) {
            self.ensure_ieee();
            let private = self.ieee_update.borrow().as_ref().expect("missing private IEEE update state").clone();
            return slicing_update(crc, &private, &data);
        }
        simple_update(crc, &table, &data)
    }

    pub(crate) fn checksum(&self, data: Slice<u8>, table: Ptr<Table>) -> u32 {
        self.update(0, table, data)
    }
    pub(crate) fn checksum_ieee(&self, data: Slice<u8>) -> u32 {
        self.ensure_ieee();
        let private = self.ieee_update.borrow().as_ref().expect("missing private IEEE update state").clone();
        slicing_update(0, &private, &data)
    }
}
