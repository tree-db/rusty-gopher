//! Explicit handwritten ordinary readonly resource constructor for the
//! checked original OpenReadOnly(path string, chunkSize int64) operation.
//! This file belongs to the user-owned adapter layer, not the compiler.
//! Geometry follows the actual selected Unix source openMmapSpanChunks,
//! mapConstructor and openReadOnlyOwnedFile normal mapping branch. No
//! file-size/page-id guesses, detached per-page copies, or decoder logic.

use crate::go_native_readonly_resource::{
    FixedUnitLayout, PendingReadOnlyFile, ReadOnlyOwnerExtent, ReadOnlyResourceError,
    ReadOnlyWindowExtent, ResourceOutcome, ResourceResult, ResourceSourceError,
};

// Explicit first profile: Linux amd64 base OS/mmap allocation granularity
// and original page size each 4096. The selected native/profile receipt
// must prove these, empty OpenOptions, base0/non-retained local ownership,
// frozen readonly input and no live mmap mutation/fault observations.
// The finite snapshot budget is an explicit adapter-scope bound, NOT an
// original Pager file size limit or a fixture-specific extent.
const PAGE_BYTES: u64 = 4096;
const OS_GRANULARITY_BYTES: u64 = 4096;
const MAX_SNAPSHOT_BYTES: u64 = 256 << 20;
const ADAPTIVE_SPAN: u64 = 4 << 20;
const MEDIUM_FILE: u64 = 64 << 20;
const MEDIUM_SPAN: u64 = 64 << 20;
const LARGE_FILE: u64 = 4 << 30;
const LARGE_SPAN: u64 = 256 << 20;

fn unsupported(reason: &'static str) -> ReadOnlyResourceError {
    ReadOnlyResourceError::InvalidLayout(reason)
}

fn add(a: u64, b: u64) -> ResourceResult<u64> {
    a.checked_add(b).ok_or(unsupported("mapping extent overflow"))
}

fn mul(a: u64, b: u64) -> ResourceResult<u64> {
    a.checked_mul(b).ok_or(unsupported("mapping extent overflow"))
}

fn max_mmap_span_chunks(chunk: u64) -> u64 {
    // The actual selected Unix nativePartialMappingSupported() is true.
    if chunk == 0 || chunk >= ADAPTIVE_SPAN || ADAPTIVE_SPAN % chunk != 0 {
        1
    } else {
        ADAPTIVE_SPAN / chunk
    }
}

fn open_mmap_span_chunks(chunk: u64, file_bytes: u64) -> u64 {
    if chunk == 0 {
        return 1;
    }
    let mut target = if file_bytes >= LARGE_FILE {
        LARGE_SPAN
    } else if file_bytes >= MEDIUM_FILE {
        MEDIUM_SPAN
    } else {
        ADAPTIVE_SPAN
    };
    if chunk >= target || target % chunk != 0 {
        return max_mmap_span_chunks(chunk);
    }
    let max_int_bytes = i64::MAX as u64;
    if target > max_int_bytes {
        target = (max_int_bytes / chunk) * chunk;
    }
    if target <= chunk {
        1
    } else {
        target / chunk
    }
}

fn original_readonly_layout(file_bytes: u64, chunk: u64) -> ResourceResult<FixedUnitLayout> {
    if file_bytes == 0 || file_bytes > MAX_SNAPSHOT_BYTES || file_bytes % PAGE_BYTES != 0
        || chunk == 0 || chunk % PAGE_BYTES != 0
    {
        return Err(unsupported("outside finite nonempty readonly snapshot geometry"));
    }
    let full_chunks = file_bytes / chunk;
    let chunks = if file_bytes % chunk == 0 {
        full_chunks
    } else {
        add(full_chunks, 1)?
    };
    let count = usize::try_from(chunks).map_err(|_| unsupported("chunk count overflow"))?;
    let max_span = open_mmap_span_chunks(chunk, file_bytes);
    let mut owners = Vec::new();
    let mut windows = Vec::new();
    owners.try_reserve_exact(count).map_err(|_| ReadOnlyResourceError::Allocation)?;
    windows.try_reserve_exact(count).map_err(|_| ReadOnlyResourceError::Allocation)?;

    let mut i = 0;
    while i < chunks {
        let offset = mul(i, chunk)?;
        let owner = owners.len();
        if i < full_chunks && max_span > 1 {
            let span = (full_chunks - i).min(max_span);
            let owner_bytes = mul(span, chunk)?;
            owners.push(ReadOnlyOwnerExtent { file_offset: offset, bytes: owner_bytes });
            for k in 0..span {
                let owner_offset = mul(k, chunk)?;
                let file_offset = add(offset, owner_offset)?;
                // Go's two-index subchunk preserves capacity remaining
                // inside the original shared mapping owner.
                windows.push(ReadOnlyWindowExtent {
                    owner,
                    first_unit: file_offset / PAGE_BYTES,
                    units: chunk / PAGE_BYTES,
                    owner_offset,
                    visible_bytes: chunk,
                    capacity_bytes: owner_bytes.checked_sub(owner_offset)
                        .ok_or(unsupported("subchunk capacity underflow"))?,
                });
            }
            i = add(i, span)?;
        } else {
            let remaining = file_bytes.checked_sub(offset)
                .ok_or(unsupported("chunk offset beyond file"))?;
            let length = chunk.min(remaining);
            // Original final partial chunk, or one complete single owner.
            owners.push(ReadOnlyOwnerExtent { file_offset: offset, bytes: length });
            windows.push(ReadOnlyWindowExtent {
                owner,
                first_unit: offset / PAGE_BYTES,
                units: length / PAGE_BYTES,
                owner_offset: 0,
                visible_bytes: length,
                capacity_bytes: length,
            });
            i = add(i, 1)?;
        }
    }
    Ok(FixedUnitLayout {
        unit_bytes: PAGE_BYTES,
        logical_units: file_bytes / PAGE_BYTES,
        owners,
        windows,
    })
}

pub(crate) fn invoke(a0: super::Arg0, a1: super::Arg1) -> super::Result {
    let path: Vec<u8> = a0;
    let chunk_size: i64 = a1;
    if !cfg!(all(target_os = "linux", target_arch = "x86_64")) {
        return ResourceOutcome::Unsupported(unsupported("different native host profile"));
    }
    if chunk_size <= 0 {
        // Actual original OpenReadOnlyWithOptions returns the same
        // source ErrFileSize singleton for this semantic guard.
        return ResourceOutcome::SourceError(ResourceSourceError::FileSize);
    }
    let chunk = chunk_size as u64;
    if chunk % PAGE_BYTES != 0 || chunk % OS_GRANULARITY_BYTES != 0 {
        // Original fmt.Errorf guard text/failure is outside this selected
        // ordinary profile; do not relabel it as the ErrFileSize sentinel.
        return ResourceOutcome::Unsupported(unsupported("original chunk alignment error outside profile"));
    }
    let file = match PendingReadOnlyFile::open(&path) {
        Ok(file) => file,
        Err(error) => return ResourceOutcome::Unsupported(error),
    };
    let file_bytes = file.physical_bytes();
    if file_bytes % PAGE_BYTES != 0 {
        // Under ordinary successful cleanup, original source returns
        // ErrFileSize. The generated bridge must load that SAME actual
        // original source root, never allocate equivalent error text.
        return ResourceOutcome::SourceError(ResourceSourceError::FileSize);
    }
    if file_bytes == 0 || file_bytes > MAX_SNAPSHOT_BYTES {
        // Original zero-size or larger mappings may be valid; this
        // explicit finite snapshot profile does not represent them.
        return ResourceOutcome::Unsupported(unsupported("outside finite readonly snapshot budget"));
    }
    let layout = match original_readonly_layout(file_bytes, chunk) {
        Ok(layout) => layout,
        Err(error) => return ResourceOutcome::Unsupported(error),
    };
    // Default original OpenOptions; original verification flag starts
    // false and is set by the separately checked actual method.
    ResourceOutcome::from(file.finish(layout, MAX_SNAPSHOT_BYTES, false))
}
