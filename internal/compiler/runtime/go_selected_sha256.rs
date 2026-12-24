//! Explicit manually owned one-shot SHA-256 capsule kernel.
//! Kernel choice: RustCrypto sha2 = "=0.10.9", existing legacy
//! repository candidate. Exact reviewed lock/source/checksum/features
//! and license custody are mandatory before any selected linkage.
//! No Go streaming Hash, crypto.RegisterHash, FIPS mode or service
//! indicator, CPU feature observer, or other Go init claim follows.
//! The generated caller must first prove the selected actual canonical
//! Sum256 direct-call and independent owned array ABI and fixed ordinary
//! launch/dependency/observer contract. No active registration here.

use crate::go_memory::{Array, Slice};
use sha2::{Digest, Sha256};

pub(crate) fn sum256(data: Slice<u8>) -> Array<u8, 32> {
    // Read exactly the visible bytes of the already sampled Go slice
    // descriptor, in order. No cap read, mutable alias, retained header,
    // user callback or ffi. Nil and nonnil empty both hash the empty data.
    // Chunking avoids a second heap allocation proportional to input.
    let len = data.len();
    let mut offset = 0i64;
    let mut block = [0u8; 4096];
    let mut hash = Sha256::new();
    while offset < len {
        let n = (len - offset).min(block.len() as i64) as usize;
        for (j, slot) in block[..n].iter_mut().enumerate() {
            *slot = data.get(offset + j as i64);
        }
        hash.update(&block[..n]);
        offset += n as i64;
    }
    let digest = hash.finalize();
    let mut result = [0u8; 32];
    result.copy_from_slice(&digest[..]);
    // Independent owned Go array value, not a slice or private hasher
    // buffer view; comparison/copy/field/array-place semantics stay in
    // the ordinary existing typed IR/memory backend.
    Array(result)
}
