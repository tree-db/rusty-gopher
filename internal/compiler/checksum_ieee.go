package compiler

// The exact ChecksumIEEE adapter works directly on the current shared
// slice window. It doesn't expose generic hash.Hash32 or CRC tables.
func (c *Compiler) emitChecksumIEEE() {
	if !c.usesChecksumIEEE {
		return
	}
	c.files["src/go_std.rs"] = append(c.files["src/go_std.rs"], []byte(checksumIEEERuntime)...)
	stamp := c.files["go2rust-stdlib-adapters.json"]
	c.files["go2rust-stdlib-adapters.json"] = append(stamp[:len(stamp)-3], []byte(",\"hash/crc32.ChecksumIEEE\"]}\n")...)
}

const checksumIEEERuntime = `
const fn crc32_ieee_table() -> [u32; 256] {
    let mut table = [0u32; 256];
    let mut i = 0;
    while i < table.len() {
        let mut code = i as u32;
        let mut bits = 0;
        while bits < 8 {
            code = if code & 1 != 0 { (code >> 1) ^ 0xedb8_8320 } else { code >> 1 };
            bits += 1;
        }
        table[i] = code;
        i += 1;
    }
    table
}

static CRC32_IEEE_TABLE: [u32; 256] = crc32_ieee_table();

pub fn checksum_ieee(data: Slice<u8>) -> u32 {
    data.with_values(|bytes| {
        let mut crc = u32::MAX;
        for &b in bytes {
            crc = CRC32_IEEE_TABLE[((crc ^ u32::from(b)) & 0xff) as usize] ^ (crc >> 8);
        }
        !crc
    })
}
`
