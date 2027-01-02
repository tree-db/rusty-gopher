// Copyright 2022, 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found at LICENSE-Go in the generated project.
//
// Source-faithful Go1.26.3 sort.Stable / zsortinterface.go callback order.
// Len is evaluated once by the checked caller, no keys/data are detached.
// All index arithmetic follows the selected Go int64 domain.
trait StableOps {
    fn less(&mut self,a:i64,b:i64)->bool;
    fn swap(&mut self,a:i64,b:i64);
}
struct Callbacks<L,S>{less:L,swap:S}
impl<L:FnMut(i64,i64)->bool,S:FnMut(i64,i64)> StableOps for Callbacks<L,S>{
    fn less(&mut self,a:i64,b:i64)->bool{(self.less)(a,b)}
    fn swap(&mut self,a:i64,b:i64){(self.swap)(a,b)}
}
fn midpoint(a:i64,b:i64)->i64{((a.wrapping_add(b) as u64)>>1) as i64}
fn insertion_sort<D:StableOps>(d:&mut D,a:i64,b:i64){
    let mut i=a.wrapping_add(1);
    while i<b{
        let mut j=i;
        while j>a&&d.less(j,j.wrapping_sub(1)){
            d.swap(j,j.wrapping_sub(1));
            j=j.wrapping_sub(1);
        }
        i=i.wrapping_add(1);
    }
}
fn swap_range<D:StableOps>(d:&mut D,a:i64,b:i64,n:i64){
    let mut i=0i64;
    while i<n{
        d.swap(a.wrapping_add(i),b.wrapping_add(i));
        i=i.wrapping_add(1);
    }
}
fn rotate<D:StableOps>(d:&mut D,a:i64,m:i64,b:i64){
    let mut i=m.wrapping_sub(a);
    let mut j=b.wrapping_sub(m);
    while i!=j{
        if i>j{
            swap_range(d,m.wrapping_sub(i),m,j);
            i=i.wrapping_sub(j);
        }else{
            swap_range(d,m.wrapping_sub(i),m.wrapping_add(j).wrapping_sub(i),i);
            j=j.wrapping_sub(i);
        }
    }
    swap_range(d,m.wrapping_sub(i),m,i);
}
fn sym_merge<D:StableOps>(d:&mut D,a:i64,m:i64,b:i64){
    if m.wrapping_sub(a)==1{
        let mut i=m;
        let mut j=b;
        while i<j{
            let h=midpoint(i,j);
            if d.less(h,a){i=h.wrapping_add(1);}else{j=h;}
        }
        let mut k=a;
        while k<i.wrapping_sub(1){
            d.swap(k,k.wrapping_add(1));
            k=k.wrapping_add(1);
        }
        return;
    }
    if b.wrapping_sub(m)==1{
        let mut i=a;
        let mut j=m;
        while i<j{
            let h=midpoint(i,j);
            if !d.less(m,h){i=h.wrapping_add(1);}else{j=h;}
        }
        let mut k=m;
        while k>i{
            d.swap(k,k.wrapping_sub(1));
            k=k.wrapping_sub(1);
        }
        return;
    }
    let mid=midpoint(a,b);
    let n=mid.wrapping_add(m);
    let (mut start,mut r)=if m>mid{(n.wrapping_sub(b),mid)}else{(a,m)};
    let p=n.wrapping_sub(1);
    while start<r{
        let c=midpoint(start,r);
        if !d.less(p.wrapping_sub(c),c){start=c.wrapping_add(1);}else{r=c;}
    }
    let end=n.wrapping_sub(start);
    if start<m&&m<end{rotate(d,start,m,end);}
    if a<start&&start<mid{sym_merge(d,a,start,mid);}
    if mid<end&&end<b{sym_merge(d,mid,end,b);}
}
pub(crate) fn stable_interface<L:FnMut(i64,i64)->bool,S:FnMut(i64,i64)>(n:i64,less:L,swap:S){
    let mut d=Callbacks{less,swap};
    let mut block_size=20i64;
    let mut a=0i64;
    let mut b=block_size;
    while b<=n{
        insertion_sort(&mut d,a,b);
        a=b;
        b=b.wrapping_add(block_size);
    }
    insertion_sort(&mut d,a,n);
    while block_size<n{
        a=0;
        b=2i64.wrapping_mul(block_size);
        while b<=n{
            sym_merge(&mut d,a,a.wrapping_add(block_size),b);
            a=b;
            b=b.wrapping_add(2i64.wrapping_mul(block_size));
        }
        let m=a.wrapping_add(block_size);
        if m<n{sym_merge(&mut d,a,m,n);}
        block_size=block_size.wrapping_mul(2);
    }
}
