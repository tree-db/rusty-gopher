package compiler

const nativeLoggingRuntime = `
use std::io::{self, Write};
use std::time::{SystemTime, UNIX_EPOCH};
use std::ffi::{c_char,c_int,c_long};

// Only compiled under the Linux x86_64 GNU LP64 cfg. This is glibc's
// LP64 time_t/struct tm ABI, not x32 or an arbitrary libc's interface.
#[repr(C)]
struct Calendar {
    sec: c_int, min: c_int, hour: c_int, day: c_int, month: c_int, year: c_int,
    wday: c_int, yday: c_int, dst: c_int,
    offset: c_long, zone: *const c_char,
}
const _: () = {
    assert!(std::mem::size_of::<c_long>() == 8);
    assert!(std::mem::size_of::<Calendar>() == 56);
    assert!(std::mem::align_of::<Calendar>() == 8);
    assert!(std::mem::offset_of!(Calendar, offset) == 40);
    assert!(std::mem::offset_of!(Calendar, zone) == 48);
};
unsafe extern "C" {
    fn localtime_r(t: *const c_long, out: *mut Calendar) -> *mut Calendar;
    fn gmtime_r(t: *const c_long, out: *mut Calendar) -> *mut Calendar;
}

struct Stamp { t: Calendar, nanos: u32 }

impl Stamp {
    fn now(utc: bool) -> Self {
        let nanos = match SystemTime::now().duration_since(UNIX_EPOCH) {
            Ok(d) => d.as_nanos() as i128,
            Err(e) => -(e.duration().as_nanos() as i128),
        };
        let sec = c_long::try_from(nanos.div_euclid(1_000_000_000)).expect("qualified native time");
        let mut out = std::mem::MaybeUninit::<Calendar>::uninit();
        // SAFETY: pointers are to the live time_t value and suitably
        // aligned writable storage for the target's struct tm.
        let result = unsafe { if utc { gmtime_r(&sec,out.as_mut_ptr()) } else { localtime_r(&sec,out.as_mut_ptr()) } };
        assert!(!result.is_null(),"qualified local calendar");
        // SAFETY: the selected function returned a non-null pointer
        // after initializing the supplied struct tm.
        let t = unsafe { out.assume_init() };
        assert!((-1900..=8099).contains(&t.year),"qualified calendar year");
        Self { t, nanos: nanos.rem_euclid(1_000_000_000) as u32 }
    }

    fn rfc3339_nano(&self) -> String {
        let Calendar { year:y,month:m,day:d,hour:h,min,sec,offset,.. } = self.t;
        let mut s = format!("{:04}-{:02}-{d:02}T{h:02}:{min:02}:{sec:02}",y+1900,m+1);
        if self.nanos != 0 {
            let frac = format!("{:09}",self.nanos);
            s.push('.');
            s.push_str(frac.trim_end_matches('0'));
        }
        if offset == 0 {
            s.push('Z');
        } else {
            let mins = offset / 60;
            let sign = if mins < 0 { '-' } else { '+' };
            let n = mins.unsigned_abs();
            use std::fmt::Write as _;
            let _ = write!(&mut s,"{sign}{:02}:{:02}",n/60,n%60);
        }
        s
    }
}

pub(crate) fn classic(flags: u8, prefix: &[u8], file: &[u8], line: u32, msg: &[u8]) -> Vec<u8> {
    let t = Stamp::now(flags & 32 != 0);
    let mut out = Vec::new();
    if flags & 64 == 0 { out.extend_from_slice(prefix); }
    if flags & 1 != 0 {
        out.extend_from_slice(format!("{:04}/{:02}/{:02} ",t.t.year+1900,t.t.month+1,t.t.day).as_bytes());
    }
    if flags & (2|4) != 0 {
        out.extend_from_slice(format!("{:02}:{:02}:{:02}",t.t.hour,t.t.min,t.t.sec).as_bytes());
        if flags & 4 != 0 {
            out.extend_from_slice(format!(".{:06}",t.nanos/1000).as_bytes());
        }
        out.push(b' ');
    }
    if flags & 16 != 0 {
        out.extend_from_slice(file);
        out.push(b':');
        out.extend_from_slice(line.to_string().as_bytes());
        out.extend_from_slice(b": ");
    }
    if flags & 64 != 0 { out.extend_from_slice(prefix); }
    out.extend_from_slice(msg);
    if out.last() != Some(&b'\n') { out.push(b'\n'); }
    out
}

fn json_string(out: &mut Vec<u8>, s: &[u8]) {
    out.push(b'"');
    let mut i = 0;
    while i < s.len() {
        let c = s[i];
        if c < 0x80 {
            match c {
                b'\\' | b'"' => out.extend_from_slice(&[b'\\',c]),
                b'\n' => out.extend_from_slice(b"\\n"),
                b'\r' => out.extend_from_slice(b"\\r"),
                b'\t' => out.extend_from_slice(b"\\t"),
                0..=0x1f => {
                    const HEX: &[u8] = b"0123456789abcdef";
                    out.extend_from_slice(b"\\u00");
                    out.extend_from_slice(&[HEX[(c>>4) as usize],HEX[(c&15) as usize]]);
                }
                _ => out.push(c),
            }
            i += 1;
            continue;
        }
        let width = match c { 0xc2..=0xdf => 2, 0xe0..=0xef => 3, 0xf0..=0xf4 => 4, _ => 1 };
        match s.get(i..i+width).filter(|chunk| std::str::from_utf8(chunk).is_ok()) {
            Some(chunk) if chunk == b"\xe2\x80\xa8" => { out.extend_from_slice(b"\\u2028"); i+=3; }
            Some(chunk) if chunk == b"\xe2\x80\xa9" => { out.extend_from_slice(b"\\u2029"); i+=3; }
            Some(chunk) => { out.extend_from_slice(chunk); i+=width; }
            None => { out.extend_from_slice(b"\\ufffd"); i+=1; }
        }
    }
    out.push(b'"');
}

pub(crate) fn info(msg: &[u8], attrs: &[(&[u8], &[u8], bool)]) -> Vec<u8> {
    let t = Stamp::now(false);
    let mut row = b"{\"time\":\"".to_vec();
    row.extend_from_slice(t.rfc3339_nano().as_bytes());
    row.extend_from_slice(b"\",\"level\":\"INFO\",\"msg\":");
    json_string(&mut row,msg);
    for &(key,value,string) in attrs {
        row.push(b',');
        json_string(&mut row,key);
        row.push(b':');
        if string { json_string(&mut row,value); } else { row.extend_from_slice(value); }
    }
    row.extend_from_slice(b"}\n");
    row
}

pub(crate) fn write_stream(stderr: bool, bytes: &[u8]) {
    if stderr {
        let mut out = io::stderr().lock();
        let _ = out.write_all(bytes);
        let _ = out.flush();
    } else {
        let mut out = io::stdout().lock();
        let _ = out.write_all(bytes);
        let _ = out.flush();
    }
}

pub(crate) fn terminate(code: i32, msg: Option<&[u8]>) -> ! {
    if let Some(msg) = msg {
        write_stream(true,&[b"panic: ",msg,b"\n"].concat());
    }
    std::process::exit(code)
}
`
