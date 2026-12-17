#[path = "../../ported/internal/mvcckey/codec.rs"]
mod f_56aee7578b7f841f;
pub use f_56aee7578b7f841f::{
    g_Append, g_AppendKeyVersionsLower, g_AppendKeyVersionsUpper, g_AppendLogicalPrefixLower,
    g_AppendLogicalPrefixUpper, g_AppendNamespaceLower, g_AppendNamespaceUpper, g_Decode,
    g_DecodeAppend, g_Encode, g_EncodedLen, g_ErrKeyTooLarge, g_ErrMalformedKey,
    g_ErrWrongNamespace, g_ErrZeroTimestamp, g_ExactVersionRange, g_InNamespace,
    g_MaxEncodedKeySize, g_TimestampSize, g_VersionAffinityPrefix, g_VersionPrefix,
    g_appendEscaped, g_escapedPrefixLen, g_grow, g_inspect, g_namespaceV1, g_prefixSuccessor,
};
#[path = "../../ported/internal/mvcckey/read_batch.rs"]
mod f_a34d11ca3884c6f2;
pub use f_a34d11ca3884c6f2::{g_MaxReadBatch, g_VersionRangeResult};
