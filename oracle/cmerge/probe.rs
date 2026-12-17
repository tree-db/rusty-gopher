use go2rust_output::go_ptr::Ptr;
use go2rust_output::go_slice::Slice;
use go2rust_output::go_string::Str;
use go2rust_output::p_4875d9bac915366c::{g_Merger as Merger, g_ModeMergeRelaxed};
use go2rust_output::p_def5d8d2e72b240d as coverage;
use std::alloc::{GlobalAlloc, Layout, System};
use std::io::{self, Write};
use std::rc::Rc;
use std::sync::atomic::{AtomicUsize, Ordering};

struct CountAlloc;
static ALLOCS: AtomicUsize = AtomicUsize::new(0);
unsafe impl GlobalAlloc for CountAlloc {
    unsafe fn alloc(&self, l: Layout) -> *mut u8 {
        ALLOCS.fetch_add(1, Ordering::Relaxed);
        unsafe { System.alloc(l) }
    }
    unsafe fn realloc(&self, p: *mut u8, l: Layout, n: usize) -> *mut u8 {
        ALLOCS.fetch_add(1, Ordering::Relaxed);
        unsafe { System.realloc(p, l, n) }
    }
    unsafe fn dealloc(&self, p: *mut u8, l: Layout) {
        unsafe { System.dealloc(p, l) }
    }
}
#[global_allocator]
static A: CountAlloc = CountAlloc;

fn hex(w: &mut impl Write, bytes: &[u8]) {
    for b in bytes {
        write!(w,"{b:02x}").unwrap();
    }
}

fn row(w: &mut impl Write, i: usize, s: usize, m: &Ptr<Merger>,
       err: Option<Rc<Str>>, over: bool, result: &[u32]) {
    write!(w,"ROW {i} {s} {} {} {over} ",Merger::g_Mode(m.clone()),Merger::g_Granularity(m.clone())).unwrap();
    if let Some(e) = err { hex(w,e.bytes()); }
    else { w.write_all(b"-").unwrap(); }
    w.write_all(b" [").unwrap();
    for (j,v) in result.iter().enumerate() {
        if j != 0 { w.write_all(b" ").unwrap(); }
        write!(w,"{v}").unwrap();
    }
    w.write_all(b"]\n").unwrap();
}

fn main() {
    let mut out=io::BufWriter::new(io::stdout().lock());
    out.write_all(b"ROW static ").unwrap();
    hex(&mut out,coverage::g_MetaFilePref);
    out.write_all(b" ").unwrap();
    hex(&mut out,coverage::g_CounterFilePref);
    out.write_all(b" ").unwrap();
    coverage::g_CovMetaMagic.with(|s| hex(&mut out,s));
    out.write_all(b" ").unwrap();
    coverage::g_CovCounterMagic.with(|s| hex(&mut out,s));
    out.write_all(b"\n").unwrap();
    for path in ["internal/asan","internal/runtime/syscall/linux","runtime","","not/a/package"] {
        writeln!(out,"ROW pkg {path:?} {}",coverage::g_HardCodedPkgID(Str::new(path.as_bytes()))).unwrap();
    }
    for i in 0..512 {
        let m=Ptr::new(Merger::default());
        let md=Str::new(&[b'm',i as u8,254]);
        let (mode,gran)=((i%7) as u8,((i/4)%4) as u8);
        row(&mut out,i,0,&m,Merger::g_SetModeAndGranularity(m.clone(),md.clone(),mode,gran),false,&[]);
        if i%2!=0 { Merger::g_SetModeMergePolicy(m.clone(),g_ModeMergeRelaxed); }
        let next_gran=if i%3==0 {(gran+1)%4} else {gran};
        row(&mut out,i,1,&m,Merger::g_SetModeAndGranularity(m.clone(),md,(mode+1)%7,next_gran),false,&[]);
        if i%4==0 { Merger::g_SaturatingAdd(m.clone(),u32::MAX-4,5); }
        let values=[0,1,u32::MAX,u32::MAX-2,3,9,1<<31,17,11];
        let b=Slice::literal((0..12).map(|j| values[(i*19+j*7)%values.len()]).collect());
        let (start,other)=(i%5,(i/5)%5);
        let dst=b.view(Some(start),Some(start+7),None);
        let count=if i%6==0 {5} else {7};
        let src=b.view(Some(other),Some(other+count),None);
        let (e,o)=Merger::g_MergeCounters(m.clone(),dst.clone(),src.clone());
        row(&mut out,i,2,&m,e,o,&b.to_vec());
        let (e,o)=Merger::g_MergeCounters(m.clone(),src,dst);
        row(&mut out,i,3,&m,e,o,&b.to_vec());
        let (e,o)=Merger::g_MergeCounters(m.clone(),Slice::default(),Slice::default());
        row(&mut out,i,4,&m,e,o,&[]);
        Merger::g_ResetModeAndGranularity(m.clone());
        let (e,o)=Merger::g_MergeCounters(m.clone(),Slice::default(),Slice::default());
        row(&mut out,i,5,&m,e,o,&[]);
    }
    out.flush().unwrap();
    let m=Ptr::new(Merger::default());
    assert!(Merger::g_SetModeAndGranularity(m.clone(),Str::new(b"alloc-probe"),
        coverage::g_CtrModeCount,coverage::g_CtrGranularityPerBlock).is_none());
    let dst=Slice::make(4096,None);
    let src=Slice::literal((0..4096).map(|i| (i%7) as u32).collect());
    let _=Merger::g_MergeCounters(m.clone(),dst.clone(),src.clone()); // same warmup as Go
    let before=ALLOCS.load(Ordering::Relaxed);
    for _ in 0..64 {
        let (err,over)=Merger::g_MergeCounters(m.clone(),dst.clone(),src.clone());
        assert!(err.is_none() && !over);
    }
    let count=ALLOCS.load(Ordering::Relaxed)-before;
    println!("ALLOC Rust {count} total in 64 merges; width {}; final {}",dst.len(),dst.get(4094));
}
