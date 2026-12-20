package compiler

// This exact stock call adapter computes an Adler-32 checksum over the
// current slice window. It does not lower hash.Hash32 or the stock package.
func (c *Compiler) emitAdler32Checksum() {
	if !c.usesAdler32Checksum {
		return
	}
	c.files["src/go_std.rs"] = append(c.files["src/go_std.rs"], []byte(adler32ChecksumRuntime)...)
	stamp := c.files["go2rust-stdlib-adapters.json"]
	c.files["go2rust-stdlib-adapters.json"] = append(stamp[:len(stamp)-3], []byte(",\"hash/adler32.Checksum\"]}\n")...)
}

const adler32ChecksumRuntime = `
pub fn adler32_checksum(data: Slice<u8>) -> u32 {
    data.with_values(|bytes| {
        // Modulo after each byte keeps both accumulators below 65521,
        // including for arbitrary input length, and matches the Adler recurrence.
        const MODULUS: u32 = 65521;
        let (mut s1, mut s2) = (1u32, 0u32);
        for &byte in bytes {
            s1 = (s1 + u32::from(byte)) % MODULUS;
            s2 = (s2 + s1) % MODULUS;
        }
        (s2 << 16) | s1
    })
}
`
