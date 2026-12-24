//! Handwritten ordinary local readonly Get operation. Actual original fast
//! path is the base0/non-retained local namespace with logical bounds;
//! CRC remains the original caller/decoder's explicit operation.
use crate::go_native_readonly_resource::{
    ReadOnlyResourceError, ResourceOutcome, ResourceSourceError,
};

const PRIMARY_READ_ROOT_LOCAL_BASE_V6: u64 = 1 << 60;

pub(crate) fn invoke(receiver: super::Receiver<'_>, a0: super::Arg0) -> super::Result {
    let page_id: u64 = a0;
    if page_id >= PRIMARY_READ_ROOT_LOCAL_BASE_V6 {
        return ResourceOutcome::Unsupported(ReadOnlyResourceError::InvalidLayout(
            "nonlocal resource namespace outside the selected profile",
        ));
    }
    let limit = match receiver.logical_count() {
        Ok(limit) => limit,
        Err(error) => return ResourceOutcome::Unsupported(error),
    };
    if page_id >= limit {
        // Actual original getLocalMapping returns nil slice and the
        // same shared source ErrPageOutOfBounds singleton. The bridge
        // resolves this role to that actual original root only.
        return ResourceOutcome::SourceError(ResourceSourceError::OutOfBounds);
    }
    // Same source-owned file backing and exact two-index chunk view.
    // Geometry/internal/host/lifecycle failures cannot be disguised as
    // the original logical bounds sentinel or a nil error.
    ResourceOutcome::from(receiver.get(page_id))
}
