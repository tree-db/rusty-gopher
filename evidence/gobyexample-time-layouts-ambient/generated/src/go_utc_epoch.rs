
use std::fmt;
use std::time::{Instant, SystemTime, UNIX_EPOCH};

const B: i128 = 1_000_000_000;

#[derive(Clone, Copy)]
pub(crate) struct Stamp {
    ns: i128,
    monotonic: Option<u128>,
    local: bool,
    unnamed_zero: bool,
}

impl Stamp {
    fn checked(ns: i128, monotonic: Option<u128>) -> Self {
        let seconds = ns.div_euclid(B);
        assert!((-62_135_596_800..=253_402_300_799).contains(&seconds), "UTC calendar outside 0001..9999");
        Self { ns, monotonic, local: true, unnamed_zero: false }
    }

    pub(crate) fn now(start: &Instant) -> Self {
        let wall = SystemTime::now();
        let monotonic = start.elapsed().as_nanos();
        let ns = match wall.duration_since(UNIX_EPOCH) {
            Ok(d) => d.as_nanos() as i128,
            Err(e) => -(e.duration().as_nanos() as i128),
        };
        // Stock Go retains a monotonic value only in its 33-bit wall
        // seconds window anchored at 1885-01-01 UTC.
        let sec = ns.div_euclid(B);
        let mono = (-2_682_288_000..(-2_682_288_000 + (1i128 << 33))).contains(&sec).then_some(monotonic);
        Self::checked(ns, mono)
    }

    pub(crate) fn from_unix(sec: i64, ns: i64) -> Self {
        Self::checked(i128::from(sec) * B + i128::from(ns), None)
    }
    pub(crate) fn from_split(units: i64, per_second: i64) -> Self {
        Self::checked(i128::from(units) * (B / i128::from(per_second)), None)
    }
    pub(crate) fn unix(self) -> i64 { self.ns.div_euclid(B) as i64 }
    pub(crate) fn unix_milli(self) -> i64 { self.ns.div_euclid(1_000_000) as i64 }
    pub(crate) fn unix_micro(self) -> i64 { self.ns.div_euclid(1_000) as i64 }
    pub(crate) fn unix_nano(self) -> i64 { self.ns as i64 }
}

// Gregorian days from Unix epoch, using March-based 400-year cycles.
// Positive day-of-era arithmetic also covers dates before the epoch.
fn civil(days: i64) -> (i64, i64, i64) {
    let z = days + 719_468;
    let era = z.div_euclid(146_097);
    let d = z.rem_euclid(146_097);
    let y = (d - d / 1_460 + d / 36_524 - d / 146_096) / 365;
    let doy = d - (365 * y + y / 4 - y / 100);
    let march_month = (5 * doy + 2) / 153;
    let m = march_month + if march_month < 10 { 3 } else { -9 };
    (era * 400 + y + if m <= 2 { 1 } else { 0 }, m, doy - (153 * march_month + 2) / 5 + 1)
}

impl fmt::Display for Stamp {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        let (offset, zone) = if self.local { ambient_epoch_zone(self.unix()) } else if self.unnamed_zero { (0, "+0000".to_owned()) } else { (0, "UTC".to_owned()) };
        let sec = self.unix() + offset;
        let (y, m, d) = civil(sec.div_euclid(86_400));
        let t = sec.rem_euclid(86_400);
        write!(f, "{y:04}-{m:02}-{d:02} {:02}:{:02}:{:02}", t / 3600, t / 60 % 60, t % 60)?;
        let mut ns = self.ns.rem_euclid(B);
        if ns != 0 {
            let mut digits = 9_usize;
            while ns % 10 == 0 {
                ns /= 10;
                digits -= 1;
            }
            write!(f, ".{ns:0digits$}")?;
        }
        let minutes = offset / 60;
        let sign = if minutes < 0 { '-' } else { '+' };
        let a = minutes.abs();
        write!(f, " {sign}{:02}{:02} {zone}", a / 60, a % 60)?;
        if let Some(ns) = self.monotonic {
            write!(f, " m=+{}.{:09}", ns / (B as u128), ns % (B as u128))?;
        }
        Ok(())
    }
}

use std::ffi::{CStr, CString, OsString, c_char, c_int, c_long};
use std::os::unix::ffi::OsStrExt;
use std::path::Path;
use std::sync::OnceLock;

#[cfg(not(all(target_os="linux", target_arch="x86_64", target_env="gnu", target_pointer_width="64")))]
compile_error!("closed ambient Epoch uses the Linux x86_64 glibc time ABI");

// Linux x86_64 glibc <time.h>; struct tm extends its nine C ints with
// signed long GMT offset and a pointer to the selected zone abbreviation.
#[repr(C)]
struct LocalTm {
    sec: c_int, min: c_int, hour: c_int, mday: c_int, mon: c_int,
    year: c_int, wday: c_int, yday: c_int, isdst: c_int,
    gmtoff: c_long, zone: *const c_char,
}
const _: () = {
    assert!(std::mem::size_of::<LocalTm>() == 56);
    assert!(std::mem::align_of::<LocalTm>() == 8);
    assert!(std::mem::offset_of!(LocalTm, gmtoff) == 40);
    assert!(std::mem::offset_of!(LocalTm, zone) == 48);
};
extern "C" {
    fn setenv(name: *const c_char, value: *const c_char, overwrite: c_int) -> c_int;
    fn tzset();
    fn localtime_r(time: *const c_long, result: *mut LocalTm) -> *mut LocalTm;
}

static IS_UTC: OnceLock<bool> = OnceLock::new();
const ZONEINFO: &str = "/usr/share/zoneinfo";

fn profile_error(reason: &str) -> ! {
    eprintln!("unsupported ambient Epoch timezone: {reason} (use --utc-clock only when the intended reference zone is UTC)");
    std::process::exit(2)
}

pub(crate) fn check_ambient_profile() {
    IS_UTC.get_or_init(|| {
        // Go resolves empty, ':' and UTC (including ':UTC') directly to
        // UTC rather than letting libc interpret an empty TZ.
        let tz = match std::env::var("TZ") {
            Ok(v) => Some(v),
            Err(std::env::VarError::NotPresent) => None,
            Err(_) => profile_error("TZ is not UTF-8"),
        };
        let zone = tz.as_deref().map(|z| z.strip_prefix(':').unwrap_or(z));
        if matches!(zone, Some("" | "UTC")) { return true; }
        if std::env::var_os("TZDIR").is_some() {
            profile_error("TZDIR can change libc lookup independently of Go");
        }
        let supported = [
            "Etc/UTC", "America/New_York", "America/Los_Angeles",
            "Pacific/Honolulu", "Asia/Kathmandu", "Europe/Amsterdam", "Europe/London",
            "Australia/Lord_Howe",
        ];
        let path = match zone {
            Some(name) if supported.contains(&name) => Path::new(ZONEINFO).join(name),
            None | Some("/etc/localtime") => Path::new("/etc/localtime").to_path_buf(),
            Some(name) if Path::new(name).starts_with(ZONEINFO) => Path::new(name).to_path_buf(),
            _ => profile_error("TZ is outside the checked system-zone set"),
        };
        let real = path.canonicalize().unwrap_or_else(|_| profile_error("zone file is unavailable"));
        // Go and glibc must consult the same system asset; don't accept
        // replacement sources, arbitrary paths, or leap-second (right/) data.
        let allowed = supported.iter().any(|name| Path::new(ZONEINFO).join(name)
            .canonicalize().ok().as_ref() == Some(&real));
        if !real.starts_with(ZONEINFO) || real.starts_with(Path::new(ZONEINFO).join("right"))
            || !allowed {
            profile_error("zone file identity is outside the checked system-zone set");
        }
        let meta = std::fs::metadata(&real).unwrap_or_else(|_| profile_error("zone file metadata cannot be read"));
        if !meta.is_file() || meta.len() > 65_536 {
            profile_error("zone file is not a bounded regular system asset");
        }
        let head = std::fs::read(&real).unwrap_or_else(|_| profile_error("zone file cannot be opened"));
        if !ordinary_tzif(&head) {
            profile_error("not a standard non-leap system TZif asset");
        }
        // Use the precise validated absolute file, not a relative zone
        // string that libc could resolve against a different default tree.
        let mut pinned = OsString::from(":");
        pinned.push(real.as_os_str());
        let pinned = CString::new(pinned.as_os_str().as_bytes())
            .unwrap_or_else(|_| profile_error("invalid absolute zone binding"));
        // SAFETY: the proved single-main grammar reaches no thread,
        // environment read/write, subprocess or user callback. This
        // process-local write happens once, before any display. setenv
        // copies both NUL-terminated strings; tzset reads that binding.
        unsafe {
            if setenv(b"TZ\0".as_ptr().cast(), pinned.as_ptr(), 1) != 0 {
                profile_error("glibc environment binding failed");
            }
            tzset();
        }
        false
    });
}

// Check both headers for supported container version and absence of leap
// records. No transitions, offsets, or rule strings are interpreted here.
fn ordinary_tzif(data: &[u8]) -> bool {
    fn header(data: &[u8]) -> bool {
        data.len() >= 44 && data.starts_with(b"TZif")
            && matches!(data[4], b'2' | b'3') && data[28..32] == [0; 4]
    }
    if !header(data) { return false; }
    let n = |i| u64::from(u32::from_be_bytes(data[i..i+4].try_into().unwrap()));
    let end_first = 44 + n(20) + n(24) + 5 * n(32) + 6 * n(36) + n(40);
    data.get(end_first as usize..).is_some_and(|h| header(h) && h[4] == data[4])
}

fn ambient_epoch_zone(seconds: i64) -> (i64, String) {
    if IS_UTC.get().copied() == Some(true) { return (0, "UTC".to_owned()); }
    // Bound this first native local profile to ordinary modern transitions
    // in the selected data, away from pre-transition and far-tail policy.
    if !(-31_536_000..=2_145_916_799).contains(&seconds) {
        profile_error("local calendar outside the certified 1969-2037 window");
    }
    let mut result = std::mem::MaybeUninit::<LocalTm>::uninit();
    let ok = unsafe { localtime_r(&seconds, result.as_mut_ptr()) };
    if ok.is_null() { profile_error("libc cannot resolve timestamp"); }
    let result = unsafe { result.assume_init() };
    if result.zone.is_null() || !(-86_400..=86_400).contains(&result.gmtoff) {
        profile_error("libc returned an invalid local zone");
    }
    let name = unsafe { CStr::from_ptr(result.zone) }.to_str()
        .unwrap_or_else(|_| profile_error("invalid zone abbreviation"));
    if name.is_empty() || !name.is_ascii() {
        profile_error("unsupported zone abbreviation");
    }
    (result.gmtoff, name.to_owned())
}

impl Stamp {
    pub(crate) fn year(self) -> i64 { civil(self.unix().div_euclid(86_400)).0 }
    pub(crate) fn month(self) -> i64 { civil(self.unix().div_euclid(86_400)).1 }
    pub(crate) fn day(self) -> i64 { civil(self.unix().div_euclid(86_400)).2 }
    pub(crate) fn hour(self) -> i64 { self.unix().rem_euclid(86_400) / 3600 }
    pub(crate) fn minute(self) -> i64 { self.unix().rem_euclid(3600) / 60 }
    pub(crate) fn second(self) -> i64 { self.unix().rem_euclid(60) }
    pub(crate) fn nanosecond(self) -> i64 { self.ns.rem_euclid(B) as i64 }
    pub(crate) fn weekday(self) -> i64 { (self.unix().div_euclid(86_400) + 4).rem_euclid(7) }
    pub(crate) fn location_utc(self) -> &'static str { "UTC" }

    fn difference(self, rhs: Self) -> i128 {
        match (self.monotonic, rhs.monotonic) {
            (Some(a),Some(b)) => (a as i128) - (b as i128),
            _ => self.ns - rhs.ns,
        }
    }
    pub(crate) fn before(self, rhs: Self) -> bool { self.difference(rhs) < 0 }
    pub(crate) fn after(self, rhs: Self) -> bool { self.difference(rhs) > 0 }
    pub(crate) fn equal(self, rhs: Self) -> bool { self.difference(rhs) == 0 }
    pub(crate) fn sub(self, rhs: Self) -> i64 {
        self.difference(rhs).clamp(i64::MIN as i128, i64::MAX as i128) as i64
    }
    pub(crate) fn add_wall(self, d: i64) -> Self {
        assert!(self.monotonic.is_none(), "proved wall-only stamp");
        Self { local: self.local, unnamed_zero: self.unnamed_zero, ..Self::checked(self.ns + i128::from(d), None) }
    }
}

pub(crate) fn month_text(m: i64) -> &'static str {
    ["January","February","March","April","May","June","July","August",
     "September","October","November","December"][(m-1) as usize]
}
pub(crate) fn weekday_text(d: i64) -> &'static str {
    ["Sunday","Monday","Tuesday","Wednesday","Thursday","Friday","Saturday"][d as usize]
}
pub(crate) fn duration_units(value: i64, unit: i64) -> f64 {
    (value / unit) as f64 + ((value % unit) as f64) / (unit as f64)
}

impl Stamp {
    pub(crate) fn from_utc_date(sec: i64, ns: i64) -> Self {
        Self { local: false, ..Self::from_unix(sec, ns) }
    }
}

impl Stamp {
    pub(crate) fn from_parse_utc(sec: i64, nsec: i64) -> Self {
        // Go Parse without a year returns year 0000. The general
        // constructors and Add retain their original 0001..9999 proof.
        assert!((-62_167_219_200..=253_402_300_799).contains(&sec));
        assert!((0..1_000_000_000).contains(&nsec));
        Self { ns: i128::from(sec) * B + i128::from(nsec), monotonic: None, local: false, unnamed_zero: false }
    }

    fn layout_parts(self) -> (i64, i64, i64, i64, i64, i64) {
        let secs = self.layout_wall_seconds();
        let (y, m, d) = civil(secs.div_euclid(86_400));
        let t = secs.rem_euclid(86_400);
        (y, m, d, t / 3600, t / 60 % 60, t % 60)
    }

    pub(crate) fn layout_rfc3339(self) -> String {
        let (y, m, d, hh, mm, ss) = self.layout_parts();
        let suffix = if self.layout_offset() == 0 { "Z".to_owned() } else { self.layout_numeric_offset() };
        format!("{y:04}-{m:02}-{d:02}T{hh:02}:{mm:02}:{ss:02}{suffix}")
    }

    pub(crate) fn layout_clock(self) -> String {
        let (_, _, _, hh, mm, _) = self.layout_parts();
        let shown = match hh % 12 { 0 => 12, n => n };
        let ampm = if hh < 12 {"AM"} else {"PM"};
        format!("{shown}:{mm:02}{ampm}")
    }

    pub(crate) fn layout_calendar(self) -> String {
        let (y, m, d, hh, mm, ss) = self.layout_parts();
        let months = ["Jan","Feb","Mar","Apr","May","Jun","Jul","Aug","Sep","Oct","Nov","Dec"];
        let weekdays = ["Sun","Mon","Tue","Wed","Thu","Fri","Sat"];
        let wk = weekdays[(self.layout_wall_seconds().div_euclid(86_400) + 4).rem_euclid(7) as usize];
        let mon = months[(m - 1) as usize];
        format!("{wk} {mon} {d:2} {hh:02}:{mm:02}:{ss:02} {y:04}")
    }

    pub(crate) fn layout_frac_utc(self) -> String {
        let (y, m, d, hh, mm, ss) = self.layout_parts();
        // Layout .999999 truncates to six digits then strips trailing
        // zeros, including the decimal point when all six are zero.
        let us = self.ns.rem_euclid(B) / 1000;
        let mut s = format!("{y:04}-{m:02}-{d:02}T{hh:02}:{mm:02}:{ss:02}");
        if us != 0 {
            let frac = format!("{us:06}");
            s.push('.');
            s.push_str(frac.trim_end_matches('0'));
        }
        s.push_str(&self.layout_numeric_offset());
        s
    }
}

pub(crate) fn layout_line(bytes: &[u8]) {
    use std::io::Write as _;
    let mut out = std::io::stdout().lock();
    let _ = out.write_all(bytes);
    let _ = out.write_all(b"\n");
}

impl Stamp {
    pub(crate) fn from_parse_numeric_zero(sec: i64, nsec: i64) -> Self {
        let local = ambient_epoch_zone(sec).0 == 0;
        Self { local, unnamed_zero: !local, ..Self::from_parse_utc(sec, nsec) }
    }

    fn layout_offset(self) -> i64 {
        if self.local { ambient_epoch_zone(self.unix()).0 } else { 0 }
    }
    fn layout_wall_seconds(self) -> i64 { self.unix() + self.layout_offset() }

    fn layout_numeric_offset(self) -> String {
        let mins = self.layout_offset() / 60;
        let sign = if mins < 0 { '-' } else { '+' };
        let m = mins.abs();
        format!("{sign}{:02}:{:02}", m / 60, m % 60)
    }

    pub(crate) fn layout_local_year(self) -> i64 { self.layout_parts().0 }
    pub(crate) fn layout_local_month(self) -> i64 { self.layout_parts().1 }
    pub(crate) fn layout_local_day(self) -> i64 { self.layout_parts().2 }
    pub(crate) fn layout_local_hour(self) -> i64 { self.layout_parts().3 }
    pub(crate) fn layout_local_minute(self) -> i64 { self.layout_parts().4 }
    pub(crate) fn layout_local_second(self) -> i64 { self.layout_parts().5 }
}
