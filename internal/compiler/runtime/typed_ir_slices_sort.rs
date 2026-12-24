// Copyright 2022, 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found at LICENSE-Go in the generated project.
//
// Source-faithful Rust adaptation of Go1.26.3 src/slices/sort.go
// (SortFunc, sortedHint, xorshift, nextPowerOfTwo) and the comparator
// pdqsort closure in src/slices/zsortanyfunc.go. This is the selected
// stock algorithm, not Rust's sort and not a detached sorted Vec.
use crate::go_callable::{nil_call, Func};
use crate::go_memory::Slice;

type Comparator<E> = Func<(E, E), i64>;

// Each comparator receives two freshly sampled Go values, not borrows.
// Do not retain a backing borrow, cache a pivot value, or move a swap
// before a callback: the actual Go closure can observe and mutate aliases.
fn less_at<E: Clone + 'static>(
    data: &Slice<E>,
    a: i64,
    b: i64,
    cmp: &Comparator<E>,
) -> bool {
    let left = data.get(a);
    let right = data.get(b);
    cmp.call_or((left, right), nil_call) < 0
}

// The original parallel assignment is data[a], data[b] = data[b], data[a].
// Sample both CURRENT values after any preceding call, then store in
// source order. Even equal indices are handled by the same operation.
fn swap_at<E: Clone + 'static>(data: &Slice<E>, a: i64, b: i64) {
    let right = data.get(b);
    let left = data.get(a);
    data.set(a, right);
    data.set(b, left);
}

fn bits_len(x: u64) -> i64 {
    i64::from(u64::BITS - x.leading_zeros())
}

pub(crate) fn sort_func<E: Clone + 'static>(data: Slice<E>, cmp: Func<(E, E), i64>) {
    let n = data.len();
    pdqsort(&data, 0, n, bits_len(n as u64), &cmp);
}

#[derive(Clone, Copy, PartialEq, Eq)]
enum SortedHint {
    Unknown,
    Increasing,
    Decreasing,
}

fn insertion_sort<E: Clone + 'static>(
    data: &Slice<E>,
    a: i64,
    b: i64,
    cmp: &Comparator<E>,
) {
    let mut i = a + 1;
    while i < b {
        let mut j = i;
        while j > a && less_at(data, j, j - 1, cmp) {
            swap_at(data, j, j - 1);
            j -= 1;
        }
        i += 1;
    }
}

fn sift_down<E: Clone + 'static>(
    data: &Slice<E>,
    lo: i64,
    hi: i64,
    first: i64,
    cmp: &Comparator<E>,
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
                cmp,
            )
        {
            child = child.wrapping_add(1);
        }
        if !less_at(data, first.wrapping_add(root), first.wrapping_add(child), cmp) {
            return;
        }
        swap_at(data, first.wrapping_add(root), first.wrapping_add(child));
        root = child;
    }
}

fn heap_sort<E: Clone + 'static>(
    data: &Slice<E>,
    a: i64,
    b: i64,
    cmp: &Comparator<E>,
) {
    let first = a;
    let lo = 0;
    let hi = b - a;
    let mut i = (hi - 1) / 2;
    while i >= 0 {
        sift_down(data, i, hi, first, cmp);
        i -= 1;
    }
    let mut i = hi - 1;
    while i >= 0 {
        swap_at(data, first, first + i);
        sift_down(data, lo, i, first, cmp);
        i -= 1;
    }
}

// Pattern-defeating quicksort, without the BlockQuicksort optimizations,
// preserving the Go stock comparisons, swaps, fallback and tail iteration.
fn pdqsort<E: Clone + 'static>(
    data: &Slice<E>,
    mut a: i64,
    mut b: i64,
    mut limit: i64,
    cmp: &Comparator<E>,
) {
    const MAX_INSERTION: i64 = 12;
    let mut was_balanced = true;
    let mut was_partitioned = true;
    loop {
        let length = b - a;
        if length <= MAX_INSERTION {
            insertion_sort(data, a, b, cmp);
            return;
        }
        if limit == 0 {
            heap_sort(data, a, b, cmp);
            return;
        }
        if !was_balanced {
            break_patterns(data, a, b);
            limit -= 1;
        }
        let (mut pivot, mut hint) = choose_pivot(data, a, b, cmp);
        if hint == SortedHint::Decreasing {
            reverse_range(data, a, b);
            pivot = (b - 1) - (pivot - a);
            hint = SortedHint::Increasing;
        }
        if was_balanced && was_partitioned && hint == SortedHint::Increasing
            && partial_insertion_sort(data, a, b, cmp)
        {
            return;
        }
        if a > 0 && !less_at(data, a - 1, pivot, cmp) {
            a = partition_equal(data, a, b, pivot, cmp);
            continue;
        }
        let (mid, already_partitioned) = partition(data, a, b, pivot, cmp);
        was_partitioned = already_partitioned;
        let (left_len, right_len) = (mid - a, b - mid);
        let balance_threshold = length / 8;
        if left_len < right_len {
            was_balanced = left_len >= balance_threshold;
            pdqsort(data, a, mid, limit, cmp);
            a = mid + 1;
        } else {
            was_balanced = right_len >= balance_threshold;
            pdqsort(data, mid + 1, b, limit, cmp);
            b = mid;
        }
    }
}

fn partition<E: Clone + 'static>(
    data: &Slice<E>,
    a: i64,
    b: i64,
    pivot: i64,
    cmp: &Comparator<E>,
) -> (i64, bool) {
    swap_at(data, a, pivot);
    let (mut i, mut j) = (a + 1, b - 1);
    while i <= j && less_at(data, i, a, cmp) {
        i += 1;
    }
    while i <= j && !less_at(data, j, a, cmp) {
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
        while i <= j && less_at(data, i, a, cmp) {
            i += 1;
        }
        while i <= j && !less_at(data, j, a, cmp) {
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

fn partition_equal<E: Clone + 'static>(
    data: &Slice<E>,
    a: i64,
    b: i64,
    pivot: i64,
    cmp: &Comparator<E>,
) -> i64 {
    swap_at(data, a, pivot);
    let (mut i, mut j) = (a + 1, b - 1);
    loop {
        while i <= j && !less_at(data, a, i, cmp) {
            i += 1;
        }
        while i <= j && less_at(data, a, j, cmp) {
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

fn partial_insertion_sort<E: Clone + 'static>(
    data: &Slice<E>,
    a: i64,
    b: i64,
    cmp: &Comparator<E>,
) -> bool {
    const MAX_STEPS: i64 = 5;
    const SHORTEST_SHIFTING: i64 = 50;
    let mut i = a + 1;
    for _ in 0..MAX_STEPS {
        while i < b && !less_at(data, i, i - 1, cmp) {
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
                if !less_at(data, j, j - 1, cmp) {
                    break;
                }
                swap_at(data, j, j - 1);
                j -= 1;
            }
        }
        if b - i >= 2 {
            let mut j = i + 1;
            while j < b {
                if !less_at(data, j, j - 1, cmp) {
                    break;
                }
                swap_at(data, j, j - 1);
                j += 1;
            }
        }
    }
    false
}

fn break_patterns<E: Clone + 'static>(data: &Slice<E>, a: i64, b: i64) {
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

fn choose_pivot<E: Clone + 'static>(
    data: &Slice<E>,
    a: i64,
    b: i64,
    cmp: &Comparator<E>,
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
            i = median_adjacent(data, i, &mut swaps, cmp);
            j = median_adjacent(data, j, &mut swaps, cmp);
            k = median_adjacent(data, k, &mut swaps, cmp);
        }
        j = median(data, i, j, k, &mut swaps, cmp);
    }
    let hint = match swaps {
        0 => SortedHint::Increasing,
        MAX_SWAPS => SortedHint::Decreasing,
        _ => SortedHint::Unknown,
    };
    (j, hint)
}

fn order2<E: Clone + 'static>(
    data: &Slice<E>,
    a: i64,
    b: i64,
    swaps: &mut i64,
    cmp: &Comparator<E>,
) -> (i64, i64) {
    if less_at(data, b, a, cmp) {
        *swaps += 1;
        return (b, a);
    }
    (a, b)
}

fn median<E: Clone + 'static>(
    data: &Slice<E>,
    a: i64,
    b: i64,
    c: i64,
    swaps: &mut i64,
    cmp: &Comparator<E>,
) -> i64 {
    let (a, b) = order2(data, a, b, swaps, cmp);
    let (b, _c) = order2(data, b, c, swaps, cmp);
    let (_a, b) = order2(data, a, b, swaps, cmp);
    b
}

fn median_adjacent<E: Clone + 'static>(
    data: &Slice<E>,
    a: i64,
    swaps: &mut i64,
    cmp: &Comparator<E>,
) -> i64 {
    median(data, a - 1, a, a + 1, swaps, cmp)
}

fn reverse_range<E: Clone + 'static>(data: &Slice<E>, a: i64, b: i64) {
    let (mut i, mut j) = (a, b - 1);
    while i < j {
        swap_at(data, i, j);
        i += 1;
        j -= 1;
    }
}
