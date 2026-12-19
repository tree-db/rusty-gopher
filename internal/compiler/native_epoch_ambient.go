package compiler

import "strings"

// Check each runtime hook before sharing it between emitted profiles.
func replaceAmbientRuntimeOnce(runtime, old, replacement string) string {
	if strings.Count(runtime, old) != 1 {
		panic("closed ambient Time rendering hook drift")
	}
	return strings.Replace(runtime, old, replacement, 1)
}

// Preserve the explicit UTC emitter and the pure Epoch path. The new
// Time-values profile records Local versus explicit UTC on each Stamp.
func ambientEpochRuntime(base string, timeValues, layouts bool) string {
	zone := "ambient_epoch_zone(self.unix())"
	ambient := nativeEpochAmbient
	if timeValues || layouts {
		base = replaceAmbientRuntimeOnce(base, "monotonic: Option<u128>,",
			"monotonic: Option<u128>,\n    local: bool,")
		base = replaceAmbientRuntimeOnce(base, "Self { ns, monotonic }",
			"Self { ns, monotonic, local: true }")
		zone = `if self.local { ambient_epoch_zone(self.unix()) } else { (0, "UTC".to_owned()) }`
	}
	if layouts {
		base = replaceAmbientRuntimeOnce(base, "    local: bool,", "    local: bool,\n    unnamed_zero: bool,")
		base = replaceAmbientRuntimeOnce(base, "Self { ns, monotonic, local: true }",
			"Self { ns, monotonic, local: true, unnamed_zero: false }")
		zone = `if self.local { ambient_epoch_zone(self.unix()) } else if self.unnamed_zero { (0, "+0000".to_owned()) } else { (0, "UTC".to_owned()) }`
		// London distinguishes a matching zero-offset Local abbreviation
		// (GMT) from explicit UTC and the unnamed numeric fallback.
		ambient = replaceAmbientRuntimeOnce(ambient, `"Europe/Amsterdam",`, `"Europe/Amsterdam", "Europe/London",`)
	}
	base = replaceAmbientRuntimeOnce(base, "let sec = self.unix();",
		"let (offset, zone) = "+zone+";\n        let sec = self.unix() + offset;")
	base = replaceAmbientRuntimeOnce(base, `f.write_str(" +0000 UTC")?;`, `let minutes = offset / 60;
        let sign = if minutes < 0 { '-' } else { '+' };
        let a = minutes.abs();
        write!(f, " {sign}{:02}{:02} {zone}", a / 60, a % 60)?;`)
	return base + ambient
}

func ambientTimeValuesRuntime(values string, layouts bool) string {
	origin := "local: self.local, "
	if layouts {
		origin += "unnamed_zero: self.unnamed_zero, "
	}
	values = replaceAmbientRuntimeOnce(values, "Self::checked(self.ns + i128::from(d), None)",
		"Self { "+origin+"..Self::checked(self.ns + i128::from(d), None) }")
	return values + `
impl Stamp {
    pub(crate) fn from_utc_date(sec: i64, ns: i64) -> Self {
        Self { local: false, ..Self::from_unix(sec, ns) }
    }
}
`
}

const nativeEpochAmbient = `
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
            "Pacific/Honolulu", "Asia/Kathmandu", "Europe/Amsterdam",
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
`
