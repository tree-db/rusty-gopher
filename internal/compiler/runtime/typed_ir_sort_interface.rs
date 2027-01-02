// Copyright 2022, 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found at LICENSE-Go in the generated project.
//
// Prospective source-faithful index adaptation of Go1.26.3 sort.Sort
// and the PDQ algorithm in src/sort/zsortinterface.go. No detached data,
// cached pivots, or Rust sorting. The caller already evaluated the one
// actual dynamic interface receiver and Len exactly once.

trait SortOps {
    fn less(&mut self, a: i64, b: i64) -> bool;
    fn swap(&mut self, a: i64, b: i64);
}
struct Callbacks<L, S> { less: L, swap: S }
impl<L: FnMut(i64,i64)->bool, S: FnMut(i64,i64)> SortOps for Callbacks<L,S> {
    fn less(&mut self,a:i64,b:i64)->bool {(self.less)(a,b)}
    fn swap(&mut self,a:i64,b:i64) {(self.swap)(a,b)}
}
fn less_at<D: SortOps>(data:&mut D,a:i64,b:i64)->bool { data.less(a,b) }
fn swap_at<D: SortOps>(data:&mut D,a:i64,b:i64) { data.swap(a,b) }
fn bits_len(x:u64)->i64 { i64::from(u64::BITS-x.leading_zeros()) }

pub(crate) fn sort_interface<L: FnMut(i64,i64)->bool,S: FnMut(i64,i64)>(n:i64, less:L, swap:S) {
    if n <= 1 { return; }
    let mut data = Callbacks{less,swap};
    pdqsort(&mut data,0,n,bits_len(n as u64));
}

#[derive(Clone, Copy, PartialEq, Eq)]
enum SortedHint {
    Unknown,
    Increasing,
    Decreasing,
}

fn insertion_sort<D: SortOps>(
    data: &mut D,
    a: i64,
    b: i64,
) {
    let mut i = a + 1;
    while i < b {
        let mut j = i;
        while j > a && less_at(data, j, j - 1) {
            swap_at(data, j, j - 1);
            j -= 1;
        }
        i += 1;
    }
}

fn sift_down<D: SortOps>(
    data: &mut D,
    lo: i64,
    hi: i64,
    first: i64,
) {
    let mut root = lo;
    loop {
        let mut child = root.wrapping_mul(2).wrapping_add(1);
        if child >= hi {
            break;
        }
        if child.wrapping_add(1) < hi
            && less_at(
                data,
                first.wrapping_add(child),
                first.wrapping_add(child).wrapping_add(1),
            )
        {
            child = child.wrapping_add(1);
        }
        if !less_at(data, first.wrapping_add(root), first.wrapping_add(child)) {
            return;
        }
        swap_at(data, first.wrapping_add(root), first.wrapping_add(child));
        root = child;
    }
}

fn heap_sort<D: SortOps>(
    data: &mut D,
    a: i64,
    b: i64,
) {
    let first = a;
    let lo = 0;
    let hi = b - a;
    let mut i = (hi - 1) / 2;
    while i >= 0 {
        sift_down(data, i, hi, first);
        i -= 1;
    }
    let mut i = hi - 1;
    while i >= 0 {
        swap_at(data, first, first + i);
        sift_down(data, lo, i, first);
        i -= 1;
    }
}

// Pattern-defeating quicksort, without the BlockQuicksort optimizations,
// preserving the Go stock comparisons, swaps, fallback and tail iteration.
fn pdqsort<D: SortOps>(
    data: &mut D,
    mut a: i64,
    mut b: i64,
    mut limit: i64,
) {
    const MAX_INSERTION: i64 = 12;
    let mut was_balanced = true;
    let mut was_partitioned = true;
    loop {
        let length = b - a;
        if length <= MAX_INSERTION {
            insertion_sort(data, a, b);
            return;
        }
        if limit == 0 {
            heap_sort(data, a, b);
            return;
        }
        if !was_balanced {
            break_patterns(data, a, b);
            limit -= 1;
        }
        let (mut pivot, mut hint) = choose_pivot(data, a, b);
        if hint == SortedHint::Decreasing {
            reverse_range(data, a, b);
            pivot = (b - 1) - (pivot - a);
            hint = SortedHint::Increasing;
        }
        if was_balanced && was_partitioned && hint == SortedHint::Increasing
            && partial_insertion_sort(data, a, b)
        {
            return;
        }
        if a > 0 && !less_at(data, a - 1, pivot) {
            a = partition_equal(data, a, b, pivot);
            continue;
        }
        let (mid, already_partitioned) = partition(data, a, b, pivot);
        was_partitioned = already_partitioned;
        let (left_len, right_len) = (mid - a, b - mid);
        let balance_threshold = length / 8;
        if left_len < right_len {
            was_balanced = left_len >= balance_threshold;
            pdqsort(data, a, mid, limit);
            a = mid + 1;
        } else {
            was_balanced = right_len >= balance_threshold;
            pdqsort(data, mid + 1, b, limit);
            b = mid;
        }
    }
}

fn partition<D: SortOps>(
    data: &mut D,
    a: i64,
    b: i64,
    pivot: i64,
) -> (i64, bool) {
    swap_at(data, a, pivot);
    let (mut i, mut j) = (a + 1, b - 1);
    while i <= j && less_at(data, i, a) {
        i += 1;
    }
    while i <= j && !less_at(data, j, a) {
        j -= 1;
    }
    if i > j {
        swap_at(data, j, a);
        return (j, true);
    }
    swap_at(data, i, j);
    i += 1;
    j -= 1;
    loop {
        while i <= j && less_at(data, i, a) {
            i += 1;
        }
        while i <= j && !less_at(data, j, a) {
            j -= 1;
        }
        if i > j {
            break;
        }
        swap_at(data, i, j);
        i += 1;
        j -= 1;
    }
    swap_at(data, j, a);
    (j, false)
}

fn partition_equal<D: SortOps>(
    data: &mut D,
    a: i64,
    b: i64,
    pivot: i64,
) -> i64 {
    swap_at(data, a, pivot);
    let (mut i, mut j) = (a + 1, b - 1);
    loop {
        while i <= j && !less_at(data, a, i) {
            i += 1;
        }
        while i <= j && less_at(data, a, j) {
            j -= 1;
        }
        if i > j {
            break;
        }
        swap_at(data, i, j);
        i += 1;
        j -= 1;
    }
    i
}

fn partial_insertion_sort<D: SortOps>(
    data: &mut D,
    a: i64,
    b: i64,
) -> bool {
    const MAX_STEPS: i64 = 5;
    const SHORTEST_SHIFTING: i64 = 50;
    let mut i = a + 1;
    for _ in 0..MAX_STEPS {
        while i < b && !less_at(data, i, i - 1) {
            i += 1;
        }
        if i == b {
            return true;
        }
        if b - a < SHORTEST_SHIFTING {
            return false;
        }
        swap_at(data, i, i - 1);
        if i - a >= 2 {
            // The original stock loop checks j >= 1, not j >= a.
            let mut j = i - 1;
            while j >= 1 {
                if !less_at(data, j, j - 1) {
                    break;
                }
                swap_at(data, j, j - 1);
                j -= 1;
            }
        }
        if b - i >= 2 {
            let mut j = i + 1;
            while j < b {
                if !less_at(data, j, j - 1) {
                    break;
                }
                swap_at(data, j, j - 1);
                j += 1;
            }
        }
    }
    false
}

fn break_patterns<D: SortOps>(data: &mut D, a: i64, b: i64) {
    let length = b - a;
    if length >= 8 {
        let mut random = length as u64;
        let modulus = 1u64 << bits_len(length as u64);
        let mut idx = a + (length / 4) * 2 - 1;
        while idx <= a + (length / 4) * 2 + 1 {
            // Actual Go xorshift.Next: unsigned fixed-width transitions.
            random ^= random << 13;
            random ^= random >> 7;
            random ^= random << 17;
            let mut other = (random & (modulus - 1)) as i64;
            if other >= length {
                other -= length;
            }
            swap_at(data, idx, a + other);
            idx += 1;
        }
    }
}

fn choose_pivot<D: SortOps>(
    data: &mut D,
    a: i64,
    b: i64,
) -> (i64, SortedHint) {
    const SHORTEST_NINTHER: i64 = 50;
    const MAX_SWAPS: i64 = 4 * 3;
    let l = b - a;
    let mut swaps = 0;
    let mut i = a + l / 4;
    let mut j = a + l / 4 * 2;
    let mut k = a + l / 4 * 3;
    if l >= 8 {
        if l >= SHORTEST_NINTHER {
            i = median_adjacent(data, i, &mut swaps);
            j = median_adjacent(data, j, &mut swaps);
            k = median_adjacent(data, k, &mut swaps);
        }
        j = median(data, i, j, k, &mut swaps);
    }
    let hint = match swaps {
        0 => SortedHint::Increasing,
        MAX_SWAPS => SortedHint::Decreasing,
        _ => SortedHint::Unknown,
    };
    (j, hint)
}

fn order2<D: SortOps>(
    data: &mut D,
    a: i64,
    b: i64,
    swaps: &mut i64,
) -> (i64, i64) {
    if less_at(data, b, a) {
        *swaps += 1;
        return (b, a);
    }
    (a, b)
}

fn median<D: SortOps>(
    data: &mut D,
    a: i64,
    b: i64,
    c: i64,
    swaps: &mut i64,
) -> i64 {
    let (a, b) = order2(data, a, b, swaps);
    let (b, _c) = order2(data, b, c, swaps);
    let (_a, b) = order2(data, a, b, swaps);
    b
}

fn median_adjacent<D: SortOps>(
    data: &mut D,
    a: i64,
    swaps: &mut i64,
) -> i64 {
    median(data, a - 1, a, a + 1, swaps)
}

fn reverse_range<D: SortOps>(data: &mut D, a: i64, b: i64) {
    let (mut i, mut j) = (a, b - 1);
    while i < j {
        swap_at(data, i, j);
        i += 1;
        j -= 1;
    }
}
