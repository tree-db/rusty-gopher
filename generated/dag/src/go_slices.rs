use crate::go_slice::Slice;

// Adapted from Go 1.26.3 slices.SortFunc and zsortanyfunc.go.
// Copyright 2022, 2023 The Go Authors. All rights reserved.
// BSD-style license: see Go third-party notices.
struct Sort<'a, T, F> {
    data: &'a Slice<T>,
    cmp: F,
}

const UNKNOWN: u8 = 0;
const INCREASING: u8 = 1;
const DECREASING: u8 = 2;

pub fn sort_func<T: Clone + Default>(data: Slice<T>, cmp: impl FnMut(T, T) -> i64) {
    let n = data.len();
    let limit = 64 - (n as u64).leading_zeros();
    Sort { data: &data, cmp }.pdq(0, n, limit);
}

impl<'a, T: Clone + Default, F: FnMut(T, T) -> i64> Sort<'a, T, F> {
    fn less(&mut self, i: i64, j: i64) -> bool {
        // Load both values before calling the comparator. A Go comparator
        // can read an alias of this buffer, even during an in-place sort.
        let a = self.data.get(i as usize);
        let b = self.data.get(j as usize);
        (self.cmp)(a, b) < 0
    }

    fn swap(&self, i: i64, j: i64) {
        self.data.sort_swap(i as usize, j as usize);
    }

    fn insert(&mut self, a: i64, b: i64) {
        for i in a + 1..b {
            let mut j = i;
            while j > a && self.less(j, j - 1) {
                self.swap(j, j - 1);
                j -= 1;
            }
        }
    }

    fn sift_down(&mut self, lo: i64, hi: i64, first: i64) {
        let mut root = lo;
        loop {
            let mut child = 2 * root + 1;
            if child >= hi {
                break;
            }
            if child + 1 < hi && self.less(first + child, first + child + 1) {
                child += 1;
            }
            if !self.less(first + root, first + child) {
                return;
            }
            self.swap(first + root, first + child);
            root = child;
        }
    }

    fn heap(&mut self, a: i64, b: i64) {
        let hi = b - a;
        for i in (0..=(hi - 1) / 2).rev() {
            self.sift_down(i, hi, a);
        }
        for i in (0..hi).rev() {
            self.swap(a, a + i);
            self.sift_down(0, i, a);
        }
    }

    fn pdq(&mut self, mut a: i64, mut b: i64, mut limit: u32) {
        let (mut balanced, mut partitioned) = (true, true);
        loop {
            let length = b - a;
            if length <= 12 {
                self.insert(a, b);
                return;
            }
            if limit == 0 {
                self.heap(a, b);
                return;
            }
            if !balanced {
                self.break_patterns(a, b);
                limit -= 1;
            }
            let (mut pivot, mut hint) = self.choose_pivot(a, b);
            if hint == DECREASING {
                self.reverse(a, b);
                pivot = (b - 1) - (pivot - a);
                hint = INCREASING;
            }
            if balanced && partitioned && hint == INCREASING && self.partial_insert(a, b) {
                return;
            }
            if a > 0 && !self.less(a - 1, pivot) {
                a = self.partition_equal(a, b, pivot);
                continue;
            }
            let (mid, done) = self.partition(a, b, pivot);
            partitioned = done;
            let (left, right, threshold) = (mid - a, b - mid, length / 8);
            if left < right {
                balanced = left >= threshold;
                self.pdq(a, mid, limit);
                a = mid + 1;
            } else {
                balanced = right >= threshold;
                self.pdq(mid + 1, b, limit);
                b = mid;
            }
        }
    }

    fn partition(&mut self, a: i64, b: i64, pivot: i64) -> (i64, bool) {
        self.swap(a, pivot);
        let (mut i, mut j) = (a + 1, b - 1);
        while i <= j && self.less(i, a) {
            i += 1;
        }
        while i <= j && !self.less(j, a) {
            j -= 1;
        }
        if i > j {
            self.swap(j, a);
            return (j, true);
        }
        self.swap(i, j);
        i += 1;
        j -= 1;
        loop {
            while i <= j && self.less(i, a) {
                i += 1;
            }
            while i <= j && !self.less(j, a) {
                j -= 1;
            }
            if i > j {
                break;
            }
            self.swap(i, j);
            i += 1;
            j -= 1;
        }
        self.swap(j, a);
        (j, false)
    }

    fn partition_equal(&mut self, a: i64, b: i64, pivot: i64) -> i64 {
        self.swap(a, pivot);
        let (mut i, mut j) = (a + 1, b - 1);
        loop {
            while i <= j && !self.less(a, i) {
                i += 1;
            }
            while i <= j && self.less(a, j) {
                j -= 1;
            }
            if i > j {
                break;
            }
            self.swap(i, j);
            i += 1;
            j -= 1;
        }
        i
    }

    fn partial_insert(&mut self, a: i64, b: i64) -> bool {
        let mut i = a + 1;
        for _ in 0..5 {
            while i < b && !self.less(i, i - 1) {
                i += 1;
            }
            if i == b {
                return true;
            }
            if b - a < 50 {
                return false;
            }
            self.swap(i, i - 1);
            if i - a >= 2 {
                // Match Go's absolute lower bound of 1 (not a + 1).
                for j in (1..i).rev() {
                    if !self.less(j, j - 1) {
                        break;
                    }
                    self.swap(j, j - 1);
                }
            }
            if b - i >= 2 {
                for j in i + 1..b {
                    if !self.less(j, j - 1) {
                        break;
                    }
                    self.swap(j, j - 1);
                }
            }
        }
        false
    }

    fn break_patterns(&self, a: i64, b: i64) {
        let len = b - a;
        if len < 8 {
            return;
        }
        let mut random = len as u64;
        let modulus = 1u64 << (64 - random.leading_zeros());
        let mid = a + (len / 4) * 2;
        for i in mid - 1..=mid + 1 {
            random ^= random << 13;
            random ^= random >> 7;
            random ^= random << 17;
            let mut other = (random & (modulus - 1)) as i64;
            if other >= len {
                other -= len;
            }
            self.swap(i, a + other);
        }
    }

    fn choose_pivot(&mut self, a: i64, b: i64) -> (i64, u8) {
        let len = b - a;
        let mut swaps = 0;
        let (mut i, mut j, mut k) = (a + len / 4, a + (len / 4) * 2, a + (len / 4) * 3);
        if len >= 8 {
            if len >= 50 {
                i = self.median(i - 1, i, i + 1, &mut swaps);
                j = self.median(j - 1, j, j + 1, &mut swaps);
                k = self.median(k - 1, k, k + 1, &mut swaps);
            }
            j = self.median(i, j, k, &mut swaps);
        }
        let hint = match swaps {
            0 => INCREASING,
            12 => DECREASING,
            _ => UNKNOWN,
        };
        (j, hint)
    }

    fn order(&mut self, a: i64, b: i64, swaps: &mut u8) -> (i64, i64) {
        if self.less(b, a) {
            *swaps += 1;
            (b, a)
        } else {
            (a, b)
        }
    }

    fn median(&mut self, a: i64, b: i64, c: i64, swaps: &mut u8) -> i64 {
        let (a, b) = self.order(a, b, swaps);
        let (b, _) = self.order(b, c, swaps);
        let (_, b) = self.order(a, b, swaps);
        b
    }

    fn reverse(&self, mut i: i64, b: i64) {
        let mut j = b - 1;
        while i < j {
            self.swap(i, j);
            i += 1;
            j -= 1;
        }
    }
}

pub fn equal<T: Clone + Default + PartialEq>(left: Slice<T>, right: Slice<T>) -> bool {
    left.with_values(|l| right.with_values(|r| l == r))
}
