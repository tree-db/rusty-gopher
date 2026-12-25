//! Bounded dict0 compressed-frame kernel for the actual local readonly reader.
//! This is a held standalone Rust ABI candidate, not an admitted compiler provider.
//! The original outer grouped frame parser retains its CRC/RID/offset/trailer checks.
//! Only original codec IDs 3 and 5 with dictionary ID zero are represented here.

#[derive(Debug)]
pub enum FrameDecodeFailure {
    RecordTooLarge,
    Corrupt,
    Zstd(std::io::Error),
    UnsupportedProfile { codec_id: u8, dict_id: u64 },
}

#[derive(Debug, PartialEq, Eq)]
pub enum DecodedFrame {
    // Original Go []byte(nil), not an allocated zero-length byte slice.
    Nil,
    Bytes(Vec<u8>),
}

pub fn decompress_dict0_frame(
    codec_id: u8,
    dict_id: u64,
    payload: &[u8],
    raw_len: u32,
    max_record_size: i64,
    go_max_int: u64,
) -> Result<DecodedFrame, FrameDecodeFailure> {
    use FrameDecodeFailure::*;
    if u64::from(raw_len) > go_max_int
        || (max_record_size > 0 && i64::from(raw_len) > max_record_size)
    {
        return Err(RecordTooLarge);
    }
    let expected = usize::try_from(raw_len).map_err(|_| RecordTooLarge)?;
    if expected == 0 {
        return if payload.is_empty() {
            Ok(DecodedFrame::Nil)
        } else {
            Err(Corrupt)
        };
    }

    // This is a profile boundary, not a replacement for Go's valid other codecs.
    // A higher-level checked admission must reject this scope explicitly rather
    // than translate this into an invented Go ErrCorrupt or a silent fallback.
    if dict_id != 0 {
        return Err(UnsupportedProfile { codec_id, dict_id });
    }
    let out = match codec_id {
        3 => zstd::bulk::decompress(payload, expected).map_err(Zstd)?,
        5 => {
            match minlz::is_minlz(payload) {
                Ok(Some(n)) if n == expected => {}
                _ => return Err(Corrupt),
            }
            let mut out = Vec::with_capacity(expected);
            minlz::decode(&mut out, payload).map_err(|_| Corrupt)?;
            out
        }
        _ => return Err(UnsupportedProfile { codec_id, dict_id }),
    };
    if out.len() != expected {
        return Err(Corrupt);
    }
    Ok(DecodedFrame::Bytes(out))
}

#[cfg(test)]
mod tests {
    use super::*;
    const LIMIT: i64 = 64 * 1024 * 1024;
    const MAXINT: u64 = i64::MAX as u64;

    #[test]
    fn zero_length_precedes_codec_dispatch_and_preserves_nil() {
        assert_eq!(decompress_dict0_frame(255, 17, &[], 0, LIMIT, MAXINT).unwrap(),
            DecodedFrame::Nil);
        assert!(matches!(decompress_dict0_frame(3, 0, &[1], 0, LIMIT, MAXINT),
            Err(FrameDecodeFailure::Corrupt)));
    }

    #[test]
    fn record_limit_precedes_all_payload_interpretation() {
        assert!(matches!(decompress_dict0_frame(5, 0, &[], 9, 8, MAXINT),
            Err(FrameDecodeFailure::RecordTooLarge)));
        assert!(matches!(decompress_dict0_frame(5, 0, &[], 9, 0, 8),
            Err(FrameDecodeFailure::RecordTooLarge)));
    }

    #[test]
    fn distinct_unsupported_scope_and_corrupt_minlz() {
        assert!(matches!(decompress_dict0_frame(3, 1, &[1], 1, LIMIT, MAXINT),
            Err(FrameDecodeFailure::UnsupportedProfile { codec_id: 3, dict_id: 1 })));
        assert!(matches!(decompress_dict0_frame(2, 0, &[1], 1, LIMIT, MAXINT),
            Err(FrameDecodeFailure::UnsupportedProfile { codec_id: 2, dict_id: 0 })));
        assert!(matches!(decompress_dict0_frame(5, 0, &[1], 1, LIMIT, MAXINT),
            Err(FrameDecodeFailure::Corrupt)));
    }

    #[test]
    fn zstd_capacity_exact_length_and_codec_failure_are_distinct() {
        let raw = b"small actual-style independent compressed block";
        let encoded = zstd::bulk::compress(raw, 1).unwrap();
        let n = raw.len() as u32;
        assert_eq!(decompress_dict0_frame(3, 0, &encoded, n, LIMIT, MAXINT).unwrap(),
            DecodedFrame::Bytes(raw.to_vec()));
        assert!(matches!(decompress_dict0_frame(3, 0, &encoded, n + 1, LIMIT, MAXINT),
            Err(FrameDecodeFailure::Corrupt)));
        assert!(matches!(decompress_dict0_frame(3, 0, &encoded, n - 1, LIMIT, MAXINT),
            Err(FrameDecodeFailure::Zstd(_))));
        assert!(matches!(decompress_dict0_frame(3, 0, &encoded[..encoded.len()-1], n, LIMIT, MAXINT),
            Err(FrameDecodeFailure::Zstd(_))));
    }

    #[test]
    fn minlz_literal_header_and_exact_decoded_length() {
        // Original MinLZ Go isMinLZ: zero marker, zero varint, then literal bytes.
        let raw = b"three bytes? no";
        let mut block = vec![0, 0];
        block.extend_from_slice(raw);
        assert_eq!(decompress_dict0_frame(5, 0, &block, raw.len() as u32, LIMIT, MAXINT).unwrap(),
            DecodedFrame::Bytes(raw.to_vec()));
        assert!(matches!(decompress_dict0_frame(5, 0, &block, raw.len() as u32 + 1, LIMIT, MAXINT),
            Err(FrameDecodeFailure::Corrupt)));
    }
}
