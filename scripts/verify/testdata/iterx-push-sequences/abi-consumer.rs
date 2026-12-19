use go2rust_output::{
    go_push_seq::{collect, values, Nil, PushSeq},
    go_slice::Slice,
    go_string::Str,
    ITERX_MODULE::{g_Filter, g_Map},
};
use std::cell::Cell;
use std::panic::{catch_unwind, AssertUnwindSafe};

fn panics(run: impl FnOnce()) -> bool {
    catch_unwind(AssertUnwindSafe(run)).is_err()
}

fn hex(bytes: &[u8]) -> String {
    bytes.iter().map(|x| format!("{x:02x}")).collect()
}

fn main() {
    std::panic::set_hook(Box::new(|_| {}));
    let owner = Slice::literal(vec![99i64, 20, 30, 4, 98]);
    let mut header = owner.view(Some(1), Some(4), Some(4));
    let values_i = values(header.clone());
    header = Slice::literal(vec![777]);
    let maps = Cell::new(0);
    let predicates = Cell::new(0);
    let mapped = g_Map(values_i.clone(), Some(|x: i64| {
        maps.set(maps.get() + 1);
        if x == 20 {
            owner.set(2, 31);
        }
        x * 10
    }));
    let filtered = g_Filter(mapped.clone(), Some(|x: i64| {
        predicates.set(predicates.get() + 1);
        x >= 200
    }));
    println!("lazy:{}:{}:{}", maps.get(), predicates.get(), header.get(0));
    filtered.drive(&mut |x| {
        println!("early:{x}");
        false
    });
    println!("stopped:{}:{}:{}", maps.get(), predicates.get(), owner.get(2));
    let got = collect(&mapped);
    // Go's %v integer slice uses spaces, including for an empty slice.
    let words = |s: &Slice<i64>| {
        format!("[{}]", s.to_vec().iter().map(i64::to_string).collect::<Vec<_>>().join(" "))
    };
    println!("replay:{}:{}:{}", words(&got), maps.get(), predicates.get());
    got.set(0, 999);
    println!("detached:{}:{}", got.get(0), owner.get(1));
    owner.set(1, 6);
    owner.set(2, 61);
    println!("live:{}:{}:{}:{}", words(&collect(&filtered)), owner.get(1), maps.get(), predicates.get());

    let no_seq = Nil::<i64>::new();
    let no_map: Option<fn(i64) -> i64> = None;
    let no_filter: Option<fn(i64) -> bool> = None;
    let empty = values(Slice::<i64>::literal(vec![]));
    let nm = g_Map(no_seq.clone(), no_map);
    let nf = g_Filter(no_seq.clone(), no_filter);
    println!("nilseq:{}:{}:{}:{}:{}", no_seq.is_nil(), nm.is_nil(), nf.is_nil(),
        panics(|| { let _ = collect(&nm); }), panics(|| { let _ = collect(&nf); }));
    println!("nilcb:{}:{}:{}:{}",
        collect(&g_Map(empty.clone(), no_map)).is_nil(),
        collect(&g_Filter(empty, no_filter)).is_nil(),
        panics(|| { let _ = collect(&g_Map(values_i.clone(), no_map)); }),
        panics(|| { let _ = collect(&g_Filter(values_i.clone(), no_filter)); }));
    for size in [0i64, 1, 3, 17, 32, 33, 64, 65, 257] {
        let ints = values(Slice::literal((-size..0).collect::<Vec<_>>()));
        let ic = collect(&g_Map(ints.clone(), Some(|x: i64| x)));
        let sc = collect(&g_Map(ints, Some(|x: i64| Str::new(x.to_string().as_bytes()))));
        println!("caps:{size}:{}:{}:{}:{}:{}:{}",
            ic.len(), ic.cap(), ic.is_nil(), sc.len(), sc.cap(), sc.is_nil());
    }
    let strings = Slice::literal(vec![Str::new(b"omit"), Str::new(b"A\0\xff"), Str::new(b"B\x80")]);
    strings.set(0, Str::new(b"X"));
    let selected = g_Filter(values(strings.view(Some(1), None, None)), Some(|x: Str| !x.bytes().is_empty()));
    for x in collect(&selected).to_vec() {
        println!("raw:{}", hex(x.bytes()));
    }
}
