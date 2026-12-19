#[path="../../ported/internal/mvcckey/codec.rs"] mod f_56aee7578b7f841f;
pub use f_56aee7578b7f841f::{g_TimestampSize,g_MaxEncodedKeySize,g_ErrZeroTimestamp,g_ErrKeyTooLarge,g_ErrWrongNamespace,g_ErrMalformedKey,g_namespaceV1,g_EncodedLen,g_Encode,g_Append,g_Decode,g_DecodeAppend,g_InNamespace,g_VersionAffinityPrefix,g_VersionPrefix,g_ExactVersionRange,g_AppendNamespaceLower,g_AppendNamespaceUpper,g_AppendLogicalPrefixLower,g_AppendLogicalPrefixUpper,g_AppendKeyVersionsLower,g_AppendKeyVersionsUpper,g_escapedPrefixLen,g_inspect,g_appendEscaped,g_grow,g_prefixSuccessor};
#[path="../../ported/internal/mvcckey/read_batch.rs"] mod f_a34d11ca3884c6f2;
pub use f_a34d11ca3884c6f2::{g_MaxReadBatch,g_VersionRangeResult};
#[cfg(test)] #[path="../../ported/internal/mvcckey/codec_test.rs"] mod f_91bd9f2db6359d36;
#[cfg(test)] pub use f_91bd9f2db6359d36::{g_allBytes};
